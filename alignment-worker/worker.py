"""Single-job worker. A supervisor owns the lease while a child decodes audio."""

import base64
import multiprocessing as mp
import os
import signal
import subprocess
import tempfile
import time
from functools import lru_cache
from pathlib import Path

import httpx

from alignment import align

MODEL_REVISION = "536b0662742c02347bc0e980a01041f333bce120"


@lru_cache(maxsize=1)
def model():
    from faster_whisper import WhisperModel

    return WhisperModel(
        os.environ["WHISPER_MODEL"],
        device="cpu",
        compute_type="int8",
        cpu_threads=int(os.getenv("THREADS", "5")),
    )


def windows(samples):
    import numpy as np

    # Stay inside Whisper's 30-second context. Splitting at a quiet
    # boundary avoids lost or stretched words at internal decoder cuts.
    start = 0
    while len(samples) - start > 28 * 16000:
        low = start + 18 * 16000
        energy = (
            np.square(samples[low : low + 10 * 16000]).reshape(-1, 3200).mean(axis=1)
        )
        end = low + int(energy.argmin()) * 3200 + 1600
        yield start, samples[start:end]
        start = end
    yield start, samples[start:]


def transcribe(job, path, offset, duration, total):
    import numpy as np

    # Bound decoded memory even for a single multi-day M4B.
    process = subprocess.Popen(
        [
            "ffmpeg",
            "-nostdin",
            "-loglevel",
            "error",
            "-protocol_whitelist",
            "file",
            "-i",
            path,
            "-map",
            "0:a:0",
            "-ac",
            "1",
            "-ar",
            "16000",
            "-f",
            "s16le",
            "-",
        ],
        stdout=subprocess.PIPE,
        stderr=subprocess.DEVNULL,
    )
    try:
        base = 0
        while pcm := process.stdout.read(32000 * 300):
            if base + len(pcm) // 32 > duration + 2000:
                raise ValueError("duration")
            job.tick("speech")
            samples = np.frombuffer(pcm, dtype="<i2").astype(np.float32) / 32768
            language = job.language
            for sample, window in windows(samples):
                job.tick("speech")
                origin = base + sample // 16
                segments, _ = model().transcribe(
                    window,
                    language=language,
                    word_timestamps=True,
                    vad_filter=True,
                    beam_size=3,
                    condition_on_previous_text=False,
                )
                for segment in segments:
                    for word in segment.words:
                        start = origin + round(word.start * 1000)
                        end = min(duration, origin + round(word.end * 1000))
                        if start < end:
                            yield (
                                word.word,
                                offset + start,
                                offset + end,
                                word.probability,
                            )
                job.percent = min(
                    99, int(99 * (offset + origin + len(window) // 16) / total)
                )
            base += len(pcm) // 32
        if process.wait() or abs(duration - base) > 2000:
            raise ValueError("duration")
    finally:
        process.stdout.close()
        if process.poll() is None:
            process.kill()
        process.wait()


class Progress:
    def __init__(self, language, pipe):
        self.language, self.pipe, self.percent = language, pipe, 0

    def tick(self, stage):
        self.pipe.send((stage, self.percent))


def client():
    url = os.environ["ALIGNMENT_SERVER"].rstrip("/")
    if not url.startswith("https://") and not (
        url.startswith("http://") and os.getenv("ALLOW_PRIVATE_HTTP") == "true"
    ):
        raise ValueError("HTTPS required")
    secret = Path(os.environ["ALIGNMENT_SECRET_FILE"]).read_text().strip()
    return httpx.Client(
        base_url=url,
        headers={"Authorization": "Bearer " + secret, "X-Alignment-Windows": "1"},
        follow_redirects=False,
        trust_env=False,
        timeout=60,
    )


def align_window(api, path, job, data, scratch):
    window = data["window"]
    sentences = data["sentences"]
    total = sum(data["tracks"])
    center = target = window["center_ms"]
    index = window.get("sentence")
    # Character distances work better than sentence counts across dialogue.
    offsets = [0]
    for sentence in sentences:
        offsets.append(offsets[-1] + len(sentence) + 1)
    tried = set()
    # For audio targets every retry must still contain the playhead.
    deltas = (
        (0, 5000, -5000, 9000, -9000)
        if index is None
        else (0, 24000, -24000, 48000, -48000)
    )
    candidates = [target + delta for delta in deltas]
    while candidates and len(tried) < 5:
        center = max(0, min(total - 1, candidates.pop(0)))
        start = max(0, min(total - 30000, center - 15000))
        if any(abs(start - old) < 1000 for old in tried):
            continue
        tried.add(start)
        job.tick("download")
        parts = (
            api.get(path + "/clip", params={"center": center}).raise_for_status().json()
        )
        words = []
        for part in parts:
            with tempfile.NamedTemporaryFile(dir=scratch) as audio:
                audio.write(base64.b64decode(part["data"], validate=True))
                audio.flush()
                words.extend(
                    transcribe(
                        job, audio.name, part["start_ms"], part["duration_ms"], total
                    )
                )
        job.tick("matching")
        cues = align(sentences, words, excerpt=True)
        if any(
            (i == index if index is not None else a <= target < b)
            for i, a, b, _ in cues
        ):
            return cues
        if index is not None and cues:
            i, at, _, _ = min(cues, key=lambda cue: abs(cue[0] - index))
            estimate = at + round((offsets[index] - offsets[i]) * total / offsets[-1])
            candidates.insert(0, estimate)
    return []


def process(task, pipe, scratch):
    signal.signal(signal.SIGTERM, signal.SIG_DFL)
    os.setsid()
    path = "/jobs/" + task["id"]
    try:
        with client() as api:
            api.headers["X-Lease"] = task["lease"]
            data = api.get(path + "/input").raise_for_status().json()
            if data["algorithm"] != "small-int8-v1":
                raise ValueError("algorithm")
            job = Progress(data["language"], pipe)
            if data.get("window"):
                cues = align_window(api, path, job, data, scratch)
            else:
                total = sum(data["tracks"])
                offset, words = 0, []
                for index, duration in enumerate(data["tracks"]):
                    with tempfile.NamedTemporaryFile(dir=scratch) as audio:
                        with api.stream("GET", f"{path}/tracks/{index}") as response:
                            response.raise_for_status()
                            for block in response.iter_bytes(256 * 1024):
                                audio.write(block)
                                job.tick("download")
                        audio.flush()
                        words.extend(
                            transcribe(job, audio.name, offset, duration, total)
                        )
                    offset += duration
                job.tick("matching")
                cues = align(data["sentences"], words)
            if not cues:
                pipe.send(("error", "no_matches"))
                return
            api.post(path + "/publish", json={"cues": cues}).raise_for_status()
            pipe.send(("done", 100))
    except httpx.HTTPStatusError as exc:
        pipe.send(
            ("error", "processing" if exc.response.status_code == 422 else "download")
        )
    except httpx.HTTPError:
        pipe.send(("error", "download"))
    except (OSError, RuntimeError, ValueError, KeyError, TypeError) as exc:
        pipe.send(("error", "duration" if str(exc) == "duration" else "processing"))


def supervise(api, task):
    path = "/jobs/" + task["id"]
    headers = {"X-Lease": task["lease"]}
    ctx = mp.get_context("spawn")
    reader, writer = ctx.Pipe(False)
    with tempfile.TemporaryDirectory(prefix="alignment-") as scratch:
        child = ctx.Process(target=process, args=(task, writer, scratch))
        child.start()
        writer.close()
        stage, percent = "loading", 0
        progress = time.monotonic()
        heartbeat = 0
        try:
            while time.monotonic() - progress < 300:
                if reader.poll(1):
                    try:
                        stage, percent = reader.recv()
                    except EOFError:
                        break
                    if stage == "done":
                        return
                    if stage == "error":
                        api.post(
                            path + "/fail", headers=headers, json={"stage": percent}
                        )
                        return
                    progress = time.monotonic()
                if time.monotonic() >= heartbeat:
                    api.post(
                        path + "/heartbeat",
                        headers=headers,
                        timeout=20,
                        json={"stage": stage, "percent": percent},
                    ).raise_for_status()
                    heartbeat = time.monotonic() + 30
        finally:
            reader.close()
            try:
                os.killpg(child.pid, signal.SIGKILL)
            except ProcessLookupError:
                child.kill()
            child.join()


def stop(signum, frame):
    raise SystemExit(0)


def warm_model():
    from faster_whisper.utils import download_model

    os.environ["WHISPER_MODEL"] = download_model("small", revision=MODEL_REVISION)
    model()


def run():
    signal.signal(signal.SIGTERM, stop)
    warm_model()
    print("Model ready. Waiting for audiobook jobs.", flush=True)
    with client() as api:
        while True:
            try:
                response = api.post("/claim").raise_for_status()
                if response.status_code == 200:
                    supervise(api, response.json())
                    continue
            except httpx.HTTPError:
                print("Worker connection interrupted", flush=True)
            time.sleep(5)


if __name__ == "__main__":
    run()

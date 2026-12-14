import json
import subprocess
import tempfile
import unittest
from pathlib import Path
from unittest.mock import Mock, patch

import httpx

import worker
from alignment import align


def speech(words):
    return [
        (word, i * 500, i * 500 + 400, 0.97) for i, word in enumerate(words.split())
    ]


class AlignmentTest(unittest.TestCase):
    def test_omissions_and_insertions_do_not_shift_the_next_page(self):
        first = "Did the garden look any different after the winter frost had thawed?"
        last = "Birds sang loudly in the trees along the edge of the road."
        words = speech(
            "opening credits by the publisher " + first + " another chapter " + last
        )
        cues = align([first, "This passage was omitted in the recording.", last], words)
        self.assertEqual([0, 2], [c[0] for c in cues])
        self.assertEqual(2500, cues[0][1])
        self.assertEqual(words[-12][1], cues[1][1])
        self.assertLess(cues[0][2], cues[1][1])

    def test_repeated_and_low_confidence_text(self):
        repeated = "We ran as fast as we could without looking behind us."
        self.assertEqual([], align([repeated, repeated], speech(repeated)))
        self.assertEqual(
            [], align([repeated], [(w, a, b, 0.1) for w, a, b, _ in speech(repeated)])
        )

    def test_french_accents_and_apostrophes(self):
        text = "Le matin, à l’entrée du village, on a enfin retrouvé la petite chèvre."
        cues = align(
            [text],
            speech(
                "le matin a l'entree du village on a enfin retrouve la petite chevre"
            ),
        )
        self.assertEqual([[0, 0, 6400, 100]], cues)


class WorkerTest(unittest.TestCase):
    def test_startup_model_failure_never_claims(self):
        with (
            patch.object(worker, "warm_model", side_effect=RuntimeError("no model")),
            patch.object(worker, "client") as client,
            patch("signal.signal"),
        ):
            with self.assertRaises(RuntimeError):
                worker.run()
            client.assert_not_called()

    def test_multiple_tracks_use_absolute_time_and_remove_files(self):
        text = "Did the garden look any different after the winter frost had thawed?"
        uploaded = []

        def upstream(r):
            self.assertEqual("lease", r.headers["X-Lease"])
            if r.url.path.endswith("/input"):
                return httpx.Response(
                    200,
                    json={
                        "sentences": [text],
                        "language": "en",
                        "tracks": [1500, 8000],
                        "algorithm": "small-int8-v1",
                    },
                )
            if r.url.path.endswith("/publish"):
                uploaded.append(json.loads(r.content))
                return httpx.Response(204)
            return httpx.Response(200, content=r.url.path[-1].encode())

        def decode(job, path, offset, duration, total):
            if Path(path).read_bytes() == b"0":
                return []
            return [(w, a + offset, b + offset, p) for w, a, b, p in speech(text)]

        api = httpx.Client(
            base_url="https://private", transport=httpx.MockTransport(upstream)
        )
        with (
            tempfile.TemporaryDirectory() as scratch,
            patch.object(worker, "client", return_value=api),
            patch.object(worker, "transcribe", decode),
            patch("os.setsid"),
            patch("signal.signal"),
        ):
            worker.process({"id": "job", "lease": "lease"}, Mock(), scratch)
            self.assertEqual([], list(Path(scratch).iterdir()))
            self.assertEqual(1500, uploaded[0]["cues"][0][1])

    def test_mislabeled_duration_rejected_after_decode(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "tone.m4b"
            subprocess.run(
                [
                    "ffmpeg",
                    "-v",
                    "error",
                    "-f",
                    "lavfi",
                    "-i",
                    "sine=frequency=600:duration=1",
                    "-c:a",
                    "aac",
                    path,
                ],
                check=True,
            )
            with patch.object(worker, "model") as model:
                model.return_value.transcribe.return_value = ([], None)
                with self.assertRaisesRegex(ValueError, "duration"):
                    list(
                        worker.transcribe(
                            worker.Progress("en", Mock()), path, 0, 5000, 5000
                        )
                    )

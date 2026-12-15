"""Sparse ordered word matches, followed by bounded local sequence alignment."""

import re
import unicodedata
from bisect import bisect_left
from difflib import SequenceMatcher
from itertools import pairwise

from rapidfuzz.fuzz import ratio


def tokens(text):
    folded = unicodedata.normalize("NFKD", text.casefold())
    return re.findall(
        r"[^\W_]+", "".join(c for c in folded if not unicodedata.combining(c))
    )


def unique_phrases(words, size=5):
    index = {}
    for i in range(len(words) - size + 1):
        phrase = tuple(words[i : i + size])
        index[phrase] = i if phrase not in index else None
    return index


def anchors(book, speech):
    # Longest increasing subsequence of phrases unique on both sides.
    # A whole-book SequenceMatcher degenerates on common words.
    positions = unique_phrases(book)
    ends, paths = [], []
    for phrase, j in unique_phrases(speech).items():
        i = positions.get(phrase)
        if i is None or j is None:
            continue
        k = bisect_left(ends, i)
        node = ((i, j), paths[k - 1] if k else None)
        if k == len(ends):
            ends.append(i)
            paths.append(node)
        else:
            ends[k], paths[k] = i, node
    result = []
    node = paths[-1] if paths else None
    while node:
        point, node = node
        result.append(point)
    return result[::-1]


def matches(book, speech):
    points = anchors(book, speech)
    aligned = {}
    for i, j in points:
        for n in range(5):
            aligned[i + n] = j + n
    for (a, b), (c, d) in pairwise([(-5, -5), *points, (len(book), len(speech))]):
        a, b = a + 5, b + 5
        if a >= c or b >= d or max(c - a, d - b) > 160:
            continue
        local = SequenceMatcher(None, book[a:c], speech[b:d], autojunk=False)
        for i, j, count in local.get_matching_blocks():
            for n in range(count):
                aligned[a + i + n] = b + j + n
    return aligned, [i for i, _ in points]


def align(sentences, words, *, excerpt=False):
    book, boundaries = [], [0]
    for sentence in sentences:
        book.extend(tokens(sentence))
        boundaries.append(len(book))
    speech, stamps = [], []
    for word, start, end, probability in words:
        for token in tokens(word):
            speech.append(token)
            stamps.append((start, end, probability))
    mapped, points = matches(book, speech)
    cues = []
    for index, (a, b) in enumerate(pairwise(boundaries)):
        hits = [(i, mapped[i]) for i in range(a, b) if i in mapped]
        if not hits:
            continue
        left, first = hits[0]
        right, last = hits[-1]
        # An isolated phrase (often a title or a credit) is insufficient.
        # Short dialogue needs corroboration with the same local offset.
        nearby = [
            i
            for i in range(max(0, a - 14), b + 14)
            if i in mapped
            and stamps[first][0] - 6000 < stamps[mapped[i]][0] < stamps[last][1] + 6000
            and abs(mapped[i] - i - first + left) <= 2
        ]
        if (
            len(nearby) < 10
            or not points[bisect_left(points, a - 14) : bisect_left(points, b + 10)]
        ):
            continue
        score = int(100 * len(hits) / max(b - a, last - first + 1))
        # In a short clip Whisper can omit the first word of a sentence.
        # Keep only the timed suffix when every remaining word is anchored.
        timed_suffix = (
            excerpt
            and left == a + 1
            and right == b - 1
            and len(hits) == b - left == last - first + 1
            and len(hits) >= 7
            and score >= 85
            and any(left <= i <= right - 4 for i in points)
        )
        if (left != a and not timed_suffix) or score < 80:
            # Small ASR spelling/word-boundary errors within a supported
            # passage. Do not extrapolate into an unrecognized passage.
            if b - a < 5 or left - a > 3 or b - right > 4 or len(hits) < (b - a) / 3:
                continue
            reference = "".join(book[a:b])
            starts = (
                [first] if left == a else range(max(0, first - (left - a) - 1), first)
            )
            ends = (
                [last]
                if right == b - 1
                else range(last, min(len(speech), last + b - right + 1))
            )
            candidates = [
                (int(ratio(reference, "".join(speech[x : y + 1]))), x, y)
                for x in starts
                for y in ends
                if mapped.get(a - 1, -1) < x and y < mapped.get(b, len(speech))
            ]
            if not candidates:
                continue
            score, first, last = max(candidates)
            if score < 85:
                continue
        if sum(stamps[h][2] for _, h in hits) < 0.55 * len(hits):
            continue
        start, end = stamps[first][0], stamps[last][1]
        end = min(end, stamps[last][0] + 1200)
        if end <= start or (cues and start < cues[-1][2]):
            continue
        if any(
            stamps[i][0] - stamps[i - 1][1] > 2000 for i in range(first + 1, last + 1)
        ):
            continue
        cues.append([index, start, end, score])
    return cues

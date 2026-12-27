<p align="center">
  <img src="internal/webui/static/icon.svg" alt="" width="84" height="84">
</p>

<h1 align="center">LiseurSync</h1>

<p align="center">
  A library for your ebooks and audiobooks that remembers where you left off.
</p>

<p align="center">
  <a href="https://github.com/chmouel/liseur-sync/actions/workflows/test.yaml"><img src="https://img.shields.io/github/actions/workflow/status/chmouel/liseur-sync/test.yaml?branch=main&label=tests&style=flat-square" alt="Tests"></a>
  <a href="go.mod"><img src="https://img.shields.io/github/go-mod/go-version/chmouel/liseur-sync?style=flat-square" alt="Go version"></a>
  <a href="LICENSE"><img src="https://img.shields.io/github/license/chmouel/liseur-sync?style=flat-square" alt="License"></a>
</p>

<p align="center">
  <a href="https://chmouel.github.io/liseur-sync/">Website</a> ·
  <a href="#readers">Supported readers</a> ·
  <a href="#install">Install</a> ·
  <a href="docs/deployment.md">Setup guide</a>
</p>

Start a chapter on your e-reader at home and finish it on your phone
on the train. If you have the audiobook too, you can listen on the way
back and pick up the ebook where you stopped listening.

LiseurSync runs on your own computer. It works with the books you
already have, whether you keep them in ordinary folders or use Calibre.

<p align="center">
  <a href="docs/screenshots/library.png"><img src="docs/screenshots/library.png" alt="The LiseurSync library with books arranged by cover" width="600"></a>
</p>

## Your library

LiseurSync finds new ebooks in EPUB format as you add them and leaves
the files where they are. Browse by author, see the books in a [series](docs/screenshots/library-series.png)
in reading order, or search for a line you remember from a story.

You choose which folders each person can see and where they can add or
delete books. Two people can read the same copy of a novel and keep
their own bookmarks, notes and reading histories. You can also export
a list of your books and reading progress as a CSV file you can open
in a spreadsheet.

## Readers

The built-in reader works in a browser. You can [save books for offline
reading](https://chmouel.github.io/liseur-sync/ipad/) before a trip.
Your place, highlights and notes sync when you get back online.

| If you use | What you can do |
| --- | --- |
| [Liseur on Android](https://chmouel.github.io/liseur-sync/liseur/) | Download books, pick up where you left off and sync notes, highlights and reading time. |
| [KOReader](https://chmouel.github.io/liseur-sync/koreader/) | Browse your library, sync your place and include reading time through KoInsight. |
| [CrossPoint on an Xteink reader](https://chmouel.github.io/liseur-sync/crosspoint/) | Download books and keep track of your place and reading time. |
| [Other apps that support OPDS](docs/integrating.md#opds-20) | Browse and download books in apps such as Readest, Moon+ Reader and Thorium. |

If you already use BookOrbit, a KOReader sync server or another
LiseurSync, you can [keep your place there too](docs/deployment.md#mirroring-reading-to-another-server).

<p align="center">
  <a href="docs/screenshots/reader.png"><img src="docs/screenshots/reader.png" alt="An ebook open in the built-in browser reader" width="680"></a>
</p>

## Reading history

See how much time you spent reading this week, even if you switched
devices halfway through a book. Look back at individual reading
sessions, check your pace or see your streak on the
[reading calendar](docs/screenshots/insights.png).

If you’re learning a language, save unfamiliar words with the sentences
you found them in. Review them later on another device. LiseurSync also
remembers sentences you’ve already translated.

## Audiobooks

Play a recording you own, whether it’s a single M4B file or a
[folder of audio tracks](docs/deployment.md#local-audiobooks).
LiseurSync can [match the recording to the ebook](https://chmouel.github.io/liseur-sync/narrate/)
on your computer, or use a transcript you already have. The browser
highlights the passage you’re listening to as the narrator reads.

With [Audiobookshelf](docs/deployment.md#following-an-audiobook-on-audiobookshelf),
your place carries over in both directions. You can also
[resume an ebook after listening on Spotify](https://chmouel.github.io/liseur-sync/spotify/).

## Translations and new recordings

LiseurSync can [translate a book](https://chmouel.github.io/liseur-sync/translations/)
or [make an audiobook](docs/deployment.md#narration-server) with OpenAI
or a compatible provider. You can use different providers for text and speech.
Keep a translation for yourself or share an EPUB that lets readers
switch between languages.

For a new audiobook, you can listen to a sample, choose a narrator
and give different characters their own voices. Download the finished
recording or add it to the book in your library. If you run LiseurSync
on two computers, you can have the second one make the audiobook.

If you turn these features on, anyone who can open a book can request
a translation or recording. Your providers receive the text and may
charge you even for previews.

## Ask about your books

You can [connect ChatGPT, Claude or another assistant](https://chmouel.github.io/liseur-sync/assistants/)
to find a passage you highlighted or quiz you on words you saved.
For a book you haven’t picked up in months, ask for a reminder of
who’s who up to the chapter you’ve reached. You choose what
the assistant can see and whether it can make changes to your library.

## Install

The [installer](docs/deployment.md#install-script) works on Linux and
macOS with Docker. It helps you choose your books folder and create
your first account. You can manage the library and connect your devices
from a browser.

```sh
curl -fsSL https://raw.githubusercontent.com/chmouel/liseur-sync/main/scripts/install.sh | bash
```

The [setup guide](docs/deployment.md) covers Docker Compose, backups
and access away from home. If you’re building a reading app, see the
[integration guide](docs/integrating.md) and [API reference](docs/openapi.yaml).

[Report a security issue privately](SECURITY.md) · [MIT license](LICENSE)

The screenshots show public-domain books from [Standard Ebooks](https://standardebooks.org).

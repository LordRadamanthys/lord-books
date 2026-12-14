# Lord Books

[Português](README.md) · **English**

**Your e-book library in a single program, right in the browser.** Organize EPUBs and PDFs, read on
your computer, and send books to your e-reader over USB or Wi-Fi.

It is a small, personal alternative to Calibre, written in Go: one program, no account, no cloud. Your
books stay on your computer.

![Lord Books home screen](docs/images/en/inicio.png)

[Installation](#installation) ·
[First steps](#first-steps) ·
[Features](#features) ·
[Devices](#supported-devices) ·
[Privacy](#privacy-and-security) ·
[Troubleshooting](#troubleshooting)

> **Project status:** version 0.1, under development. The interface is available in English and
> Portuguese. Keep a copy of your files before trying it with an important library.

## Installation

Download the package for your system from the [downloads page](https://github.com/LordRadamanthys/lord-books/releases/latest),
extract it and run the installer. It needs no administrator password and nothing else installed.

| System | Download | Run |
|---|---|---|
| **Windows** | `LordBooks-Windows.zip` | Right-click the ZIP, choose **Extract All** and open `Instalar.bat` |
| **macOS** | `LordBooks-Mac.zip` | Open the ZIP and double-click `Instalar.command` |
| **Linux** | `LordBooks-Linux.tar.gz` | Extract it, right-click `instalar.sh` and choose **Run as a Program** |

The file names are in Portuguese (*instalar* means install), but the installer speaks your system's
language: Portuguese if it is one of your system's languages, English otherwise.

**Your system will ask for confirmation**, because Lord Books does not have a paid digital signature yet:

- **Windows:** on the blue SmartScreen window, click **More info** and then **Run anyway**.
- **macOS:** close the warning, open **System Settings › Privacy & Security**, click **Open Anyway** and
  confirm.

Only do this if you downloaded the file from the page above.

**To open it**, look for *Lord Books* in the Start menu, Spotlight or your applications menu. The page opens
in your browser. **To quit**, use **Quit Lord Books** in the sidebar; closing the tab alone leaves it running.

**To update**, download the new package and run the installer again. **To uninstall**, use `Desinstalar.bat`
on Windows, move *Lord Books* from your user's Applications folder to the Trash on macOS, or run
`./instalar.sh --remove` on Linux. In all three cases your library is kept.

<details>
<summary>Install from source</summary>

With [Git](https://git-scm.com) and [Go 1.26 or newer](https://go.dev/dl/):

```bash
git clone https://github.com/LordRadamanthys/lord-books.git
cd lord-books
go run ./cmd/lordbooks
```

Open **http://127.0.0.1:8484** in your browser. To quit, press `Ctrl + C` in the terminal. The installers in
the `instaladores/` folder also work from here: if they don't find a prebuilt program, they compile the code.

</details>

**Optional:** with [Calibre](https://calibre-ebook.com) installed, Lord Books converts EPUB to AZW3 when
sending books to a Kindle.

## First steps

1. **Add books.** Drag EPUBs or PDFs into the window or click **+ Import book**. None at hand? Open
   **Free books** and download a classic.
2. **Read.** Double-click a book, or click **Read** in the details panel.
3. **Take it to your e-reader.** Connect the device with its cable and click **Sync device**, or turn on
   one of the **Wi-Fi connections**.

## Features

### Library

![Catalog, list mode, dark theme and accent colors](docs/images/en/biblioteca.gif)

- Imports **EPUB and PDF**, one or many at a time, including by dragging them into the window
- Repeated files are recognized by their content and are not added twice
- Title, author, cover and other data are read from the EPUB itself
- Overview with books read, average progress and books by tag, plus a shortcut to continue your current book
- **Covers** or **list** view, sorted by date added, title, author, publication date or series
- Light and dark themes, with four accent colors
- Interface in **English** or **Portuguese**: it follows your browser's language, and you can switch with
  **PT / EN** in the bottom right corner

| List mode | Dark theme |
|---|---|
| ![List mode](docs/images/en/lista.png) | ![Dark theme](docs/images/en/escuro.png) |

### Search, tags and status

![Searching by author, creating a tag and filtering by tag](docs/images/en/organizar.gif)

- Search by title or author
- Free-form tags, with a tag filter in the sidebar
- **Tags** button in the search box: check one or more tags to see the books that have all of them, combined
  with the search and the status
- **Want to read**, **Reading** and **Read** status

### Editing and metadata

![Editing a book's details](docs/images/en/editar.png)

- Edit the title, authors, series, publisher, date, ISBN, language, description and cover
- **Search online** looks the book up in Google Books and Open Library, compares it with the current data,
  and you choose field by field what to apply

### Built-in reader

![Contents, page turning, text size and reader themes](docs/images/en/leitor.gif)

- Side-by-side pages, table of contents and full screen
- Adjustable text size, font, spacing, margins and justification
- White, sepia, gray and night themes
- Remembers where you stopped in each EPUB
- PDFs open in the browser's own viewer, without these options and without saving your position

| Key | Action |
|---|---|
| `→` `↓` `PageDown` `Space` | Next page |
| `←` `↑` `PageUp` `Shift + Space` | Previous page |
| `T` | Contents |
| `F` | Full screen |
| `Esc` | Close the open panel or go back to the library |
| `Ctrl + \` (or `Cmd + \`) | Show or hide the sidebar |

### Free books

![Searching Project Gutenberg and adding a book to the library](docs/images/en/livros-gratis.gif)

Search public domain books on **Project Gutenberg**, with a language filter, and add them to your library
with one click. They are in the public domain in the United States; check the rules in your country.

You can also search **Standard Ebooks**, with carefully typeset classics in English. The download happens on
their site: the button opens the book's page, and then you import the file.

### Import from Calibre

Point it to your Calibre library folder. Lord Books **copies** the EPUB and PDF books with their cover,
authors, series, tags and description, and skips the ones you already have. The Calibre library is not changed.

### Send over USB

![Three books sent to an Xteink](docs/images/en/enviar.gif)

- Recognizes Kindle, Kobo, Xteink and plain SD cards, and shows the free space
- Sends several books at once, to the folder you choose
- Tells you when a book is already on the device, to avoid duplicates
- Shows what is on the device and lets you **copy to the library** or **delete**
- Converts EPUB to AZW3 for Kindle, if Calibre is installed
- Ejects the device safely

### Send over Wi-Fi

![Wi-Fi connections window](docs/images/en/wifi.png)

**Wi-Fi connections** has three services. All of them start turned off; the computer and the device must be on
the same network.

| Service | What it is for | Default port |
|---|---|---|
| **Wireless connection (Calibre)** | You choose on the computer and send to the device. For Xteink (*Calibre Transfer*) and KOReader | 9090 |
| **OPDS catalog** | You browse and download on the device itself. For Boox, KOReader, Moon+ Reader and others. Supports a password | 8080 |
| **Reading progress** | KOReader or CrossPoint sends where you stopped | 8081 |

The address to type on the device is shown in that window. Use `http://`, without the "s". The OPDS menus on the
device use the language chosen on the page.

### Synced reading progress

![Xteink progress read when connected over USB](docs/images/en/progresso-usb.gif)

The book's percentage, position and status are updated in two ways:

- **Over Wi-Fi**, with KOReader or the CrossPoint firmware (*kosync* protocol). Create a user and password in
  the connections window and enter the same ones on the device. Use **Binary** as the way to match books.
- **Over USB**, on an Xteink with the Licorice firmware. Just connect it with the page open. Nothing is
  written to the card during this reading. The most recent position wins, and it only goes from the device to
  the app.

## Supported devices

| Device | USB | Wi-Fi | Progress |
|---|---|---|---|
| **Xteink** | Yes (EPUB) | Calibre Transfer or OPDS | USB on Licorice; Wi-Fi on CrossPoint |
| **Kobo** | Yes (EPUB, PDF) | With KOReader | With KOReader |
| **Kindle** | Yes (AZW3, MOBI, PDF) | With KOReader | With KOReader |
| **Boox and other Android readers** | No: they use MTP and don't show up as a disk | OPDS | With KOReader |
| **SD card or USB stick** | Yes (EPUB, PDF) | — | — |

**Confirmed on a real device so far:** sending books and reading progress over USB, and the OPDS catalog, on an
Xteink. Everything else passes tests on the computer but still needs to be confirmed on each device. If you try one of them,
[tell us how it went](https://github.com/LordRadamanthys/lord-books/issues).

## Where your data lives

Everything is in the `.lordbooks` folder, inside your user folder: the database, the settings and a **copy** of
each imported book. To back up, quit the program and copy the whole folder.

**Removing** a book deletes the library's copy; the original file you imported stays where it was.

Options for those who start it from a terminal:

| Option | What it is for | Default |
|---|---|---|
| `-data` | Use another data folder | `~/.lordbooks` |
| `-addr` | Change the address or port | `127.0.0.1:8484` |
| `-open` | Open the page in the browser on start | off |
| `-google-key` | Google Books API key (or the `LORDBOOKS_GOOGLE_KEY` variable) | no key |

To try it from source without touching your own library:

```bash
go run ./cmd/lordbooks -data ./teste -addr 127.0.0.1:8585
```

## Privacy and security

- Lord Books has no account and no telemetry, and does not send your books to the internet.
- The management page only answers to your own computer.
- It goes online when you search for metadata, covers or free books. The page also loads its fonts from Google
  Fonts; without internet, it uses your system's fonts.
- The Wi-Fi services use `http://`, without encryption. Turn them on only on networks you trust and turn them
  off afterwards. The OPDS catalog is open to the network unless you set a password.

## Troubleshooting

**The device is not listed.** Make sure it shows up as a disk on your computer. Boox, other Android readers and
some newer Kindles use MTP; use Wi-Fi for those.

**The e-reader can't find the computer over Wi-Fi.** Check that both are on the same network, allow Lord Books
in the firewall and type the address with `http://`.

**On the Xteink, the OPDS catalog won't connect.** If you set a password, also fill in the user field on the
device, with any name.

**Metadata search shows "query limit exceeded".** Google Books limits use without a key. Open Library keeps
working; to use both, provide a key with `-google-key`.

**Progress can't find the book.** Choose **Binary** on the device and use the same file on both sides,
preferably one sent by Lord Books.

## For developers

```bash
go test ./...
node web/i18n_check.js   # checks that every interface text has a translation
```

| Folder | What is in it |
|---|---|
| `cmd/lordbooks` | Entry point |
| `internal/server` | API and local page |
| `internal/library`, `internal/db` | Book import and SQLite database |
| `internal/devices` | USB devices |
| `internal/wireless`, `internal/opds`, `internal/kosync` | The three Wi-Fi services |
| `instaladores` | Installers and package build (`make pacotes`) |
| `web/static` | HTML, CSS and JavaScript interface, embedded in the executable |

Bug reports and suggestions are welcome in the
[issues](https://github.com/LordRadamanthys/lord-books/issues).

## License

[MIT](LICENSE): use, modify and distribute it, keeping the copyright notice.

---

<sub>The images are recordings of the app itself, with a demo library of Project Gutenberg books. The Xteink
shown is simulated by a test card, the cursor was added to the recording, network waits were
shortened and the network address was hidden.</sub>

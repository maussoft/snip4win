# snip4win

The Snipping Tool of Windows 7 and 10 took a picture of a part of the screen,
let you draw on it and saved or copied it. snip4win brings that tool back, free
and small: New, Mode, Delay, a pen, a highlighter and an eraser, and nothing
that sends your screen anywhere. Written in Go with
[Windigo](https://github.com/rodrigocfd/windigo).

![snip4win](screenshot1.png)

It works like the original: click New, mark what you want on the screen, draw
on the snip, then copy it or save it. One tool is added. Black Out puts a
black box over what is not for others to see, and what is under the box is in
no file and on no clipboard.

There is no account, no recording, no text recognition and no AI. snip4win
does not run in the background and it does not save anything by itself. The
only network access is the update check that you start yourself.

## Features

- Four kinds of snips: a free-form snip, a rectangular snip, a window snip
  and a full-screen snip.
- A delay of 1, 2, 3, 5 or 10 seconds, to open a menu or a tooltip first.
- The screens stand still while you mark what to snip. A menu that was open
  stays open in the picture.
- A pen in red, blue, black, white or silver, with a fine, a medium or a
  thick point.
- A highlighter in yellow, green, blue, pink or orange, with a fine, a medium
  or a thick tip. It leaves dark text dark, as a marker on paper does.
- Shift keeps the line of the pen or the highlighter level, to underline or
  to highlight a line of text.
- An eraser that takes a line or a box off again.
- Black Out, for what is not for others to see: drag a box on the snip and
  what is in it is black, in the window, in the file and on the clipboard.
- Crop, to keep a part of the snip: drag a box and the rest is cut off.
- Edit with [paint4win](https://github.com/maussoft/paint4win), one click away
  for text, arrows and shapes.
- Undo and redo of everything that is drawn, erased or cropped, without a
  limit, for as long as the snip is in the window.
- A menu under the right mouse button, with Copy, Save As, Undo, Redo and
  the tools.
- Every snip goes to the clipboard at once, unless you turn that off.
- Save As a PNG file (sharp) or a JPEG file (smaller).
- Several screens, also with different scales: a snip is in the real pixels
  of every screen.
- `/clip` takes a snip straight to the clipboard, without the window.
- Follows the light and dark app mode of Windows.
- Checks for a newer release on request (Help, Check for Updates) and installs
  it, or opens the download page in a portable copy. Nothing is checked
  automatically.

## Taking a snip

New takes a snip of the kind that Mode shows. Choosing a kind in the Mode
menu takes a snip of that kind right away.

| Mode             | What you do                              | What the snip is                                      |
| ---------------- | ---------------------------------------- | ----------------------------------------------------- |
| Free-form Snip   | Draw a line around something             | What is inside the line, on white                     |
| Rectangular Snip | Drag a rectangle                         | What is in the rectangle                              |
| Window Snip      | Click a window                           | The window as it shows, with what is in front of it   |
| Full-screen Snip | Nothing                                  | All screens                                           |

The window of snip4win goes away first, so it is not in the picture. Then the
screens are shown as they were at that moment, a little paler, and you mark
what to snip on that picture. Nothing under it can be clicked by accident.
What you mark shows in its real colours, with a red line around it. Esc or
the right mouse button cancels, and the snip that was in the window stays.

With a delay the window stays while the seconds go by. The title bar tells
how many are left, and Cancel or Esc gives up the snip. Use the delay to open
what closes when you click elsewhere: a menu, a list that drops down, a
tooltip. It is still open in the picture when the seconds are over.

Things to know:

- The mouse pointer is not in a snip.
- A window snip is the rectangle of the window on the screen. On Windows 11
  the corners of a window are round, so the four corners of the snip show
  what is behind the window. A window that is partly behind another one is
  snipped with that other window in front of it.
- A window snip can be of anything that is a window to Windows: a program,
  a dialog, a menu that is open, the taskbar. The desktop is a window too.
- A free-form snip has the size of the line around it. What is outside the
  line is white.
- A program can keep its window out of screenshots, as players of protected
  video do. Such a window is black in a snip.

## Drawing on a snip

The tool that is on has a blue button. The pen is on after every start.

- Pen: draws a line. The arrow next to the button chooses the pen (red,
  blue, black, white or silver) and its point (fine, medium or thick). The
  bar under the button shows its colour.
- Highlighter: draws a wide line that leaves dark text dark. Where the line
  crosses itself it is no darker. The arrow next to the button chooses its
  colour (yellow, green, blue, pink or orange) and its tip (fine, medium or
  thick). The bar under the button shows the colour.
- Hold Shift while you draw with the pen or the highlighter to keep the
  line level: it goes left and right only, however the mouse moves up and
  down. That makes it easy to underline or to highlight a line of text. Let
  go of Shift and the line is free again.
- Eraser: a click on a line or a box takes it off. The pointer is a hand
  where there is something to take off. Hold the button down and move to
  take off everything that you pass.
- Black Out: drag a box. Esc or the right mouse button gives up a line or a
  box that is being drawn.
- Crop: drag a box around what is to stay. What is cut off is paler while
  you drag, and is gone when you let go. The window takes the size of what
  is left, and the tool that was on before is on again.
- Edit, Undo (Ctrl+Z) takes back the last thing that was drawn, erased or
  cropped and Edit, Redo (Ctrl+Y) does it again, back to the snip as it was
  taken.

The right mouse button on the snip opens a menu with Copy, Save As, Undo,
Redo, the tools and Edit with paint4win. While a line or a box is being
drawn it gives that up and opens no menu.

A snip is shown at its real size, pixel for pixel. One that is larger than
the window gets scroll bars. The mouse wheel scrolls up and down, and with
Shift left and right.

Blacking out is done when the snip is saved or copied. snip4win itself keeps
the snip as it was taken, which is what lets a box be taken off again. The
file and the clipboard get the snip with the box: the pixels under it are not
in them, in any form. A file is written new and whole, and then takes the
place of a file with the same name, so nothing of an older picture is left
at the end of it. The same goes for what Crop cut off: it is kept for Undo
and is in no file and on no clipboard.

## Editing in paint4win

The last button of the toolbar, also in the Edit menu, opens the snip in
[paint4win](https://github.com/maussoft/paint4win), as it is shown: what is
blacked out or cropped off is not in it. If paint4win is not installed,
snip4win tells that it is recommended and offers to open its download page.
A portable copy of paint4win is not found, only an installed one.

The snip goes straight to paint4win, over its standard input: no file is
written and the clipboard stays as it was. In paint4win it is a new picture
that is not saved yet. Once paint4win has the snip, snip4win closes and does
not ask to save it, also when you drew on it. If paint4win does not take the
snip, the window stays. It needs a version of paint4win after 0.0.1.

## Options

Tools, Options has the options of the Snipping Tool.

| Option                                       | What it does                                                                     |
| -------------------------------------------- | -------------------------------------------------------------------------------- |
| Hide instruction text                        | No text in the window before there is a snip, and none on the screen during one  |
| Always copy snips to the Clipboard           | On by default: a snip is on the clipboard as soon as it is taken                 |
| Prompt to save snips before exiting          | On by default: asks whether to save a snip that is not saved                     |
| Show screen overlay when snip4win is active  | On by default: the screens turn pale while you mark what to snip                 |
| Ink color                                    | The colour of the line around what you mark, red by default                      |
| Show selection ink after snips are captured  | Off by default. On, that line is on the snip too, as a border                    |

The clipboard gets the snip as it is at that moment. After drawing on it,
Edit, Copy (Ctrl+C) puts it on the clipboard again.

## Differences with the Snipping Tool

- "Show selection ink after snips are captured" is off by default, so a snip
  has no red border around it.
- Black Out, Crop, Undo and Redo are new, and so are the colours and the
  tips of the highlighter: that of the Snipping Tool is yellow and has one
  width.
- Shift keeps the line of a pen or a highlighter level. In the Snipping
  Tool a line is always drawn by hand.
- The Edit button opens the snip in paint4win. That of the Snipping Tool
  opens it in Paint 3D. snip4win closes after it.
- The delays are 1, 2, 3, 5 and 10 seconds. The Snipping Tool has 1 to 5.
- The pens are red, blue, black, white and silver, and every pen has three
  points. The Snipping Tool has no white or silver pen, and its custom pen,
  with a list of colours and a chisel tip, is left out.
- Left out too: sending a snip by e-mail, printing, GIF and MHT files and
  the URL under a snip of a web page.
- snip4win does not take the Print Screen key. See "Command line" for a key
  of your own.

## Keyboard

| Key                  | Action                                         |
| -------------------- | ---------------------------------------------- |
| Ctrl+N, Alt+N        | New snip                                       |
| Alt+M                | The Mode menu                                  |
| Alt+D                | The Delay menu                                 |
| Esc                  | Cancel a snip, or what is being drawn          |
| Shift                | Keep the line of a pen or a highlighter level  |
| Ctrl+S               | Save As                                        |
| Ctrl+C               | Copy                                           |
| Ctrl+Z               | Undo                                           |
| Ctrl+Y, Ctrl+Shift+Z | Redo                                           |
| Ctrl+W               | Close the window                               |
| F1                   | Help                                           |

The Alt keys are those of the Snipping Tool. They work when the window of
snip4win has the focus.

## Command line

    snip4win /clip
    snip4win --demo

`/clip` takes a snip of the kind that was used last, without showing the
window and without a delay. The snip goes to the clipboard and snip4win
exits. Esc cancels and exits too.

snip4win does not run in the background, so it has no key that works
everywhere. Windows can give a shortcut a key: make a shortcut to
`snip4win.exe /clip` on the desktop or in the Start menu, open its
Properties and choose a "Shortcut key", for example Ctrl+Alt+S. That key
then takes a snip to the clipboard from any program.

`--demo` is for screenshots of snip4win itself: it opens with a snip that is
made up, of a program that does not exist, and with the settings of a first
run. The saved settings are not read and not changed, so it is safe to use
next to a real install. The demo can be drawn on and saved like any snip.

## Install

Download `snip4win-<version>-amd64.msi` from the
[releases](https://github.com/maussoft/snip4win/releases) and run it. It
installs `snip4win.exe` in `%LOCALAPPDATA%\Programs\snip4win` and adds a
"snip4win" shortcut to the Start menu. It installs for the current user only,
so it does not need admin rights. Newer versions replace older ones. The
installer is signed by Maussoft B.V., see "Code signing" below.

After the install `snip4win` works in the Run box.

To use it without installing, download `snip4win-<version>-amd64.exe` instead
and run it from anywhere. It is the same program the installer installs. The
settings still go to `%APPDATA%\snip4win`, and Check for Updates opens the
download page instead of installing. For Windows on ARM there is
`snip4win-<version>-arm64.exe`, a native build that is only available as a
portable exe; the installer works there too, but runs the amd64 build
emulated.

Each release has a `SHA256SUMS` file. To check a download, compare its hash
with the one listed there, for example in PowerShell:

    Get-FileHash snip4win-<version>-amd64.exe

### Code signing

The installer and the exes are signed with a Certum code signing certificate
issued to Maussoft B.V. To check, right-click the file in Explorer, choose
Properties and open the "Digital Signatures" tab. SmartScreen may still warn
about a new release until enough people have downloaded it ("More info", "Run
anyway"). Do not run a file that is not signed by Maussoft B.V. The source and
the build script are in this repository, so you can also build the exe
yourself.

It runs on 64-bit Windows 10 and 11.

## Data

Settings (the kind of snip, the delay, the pen, the highlighter, the options,
the window
position and the folder and the format of the last file) are in
`%APPDATA%\snip4win\settings.json`. A snip is kept in memory; nothing of it
is written to disk before you save it. The only network access is the update
check you start yourself.

snip4win keeps no log. When you record a problem in bugs4win, snip4win sends to
it what you do and what it does, with pictures of its windows, until you stop the
recording. What you type in password boxes is left out.

## Build (on Linux)

Install the tools once:

    sudo apt install jq wixl msitools wine
    go install github.com/tc-hib/go-winres@latest

The icon, manifest (visual styles, DPI awareness) and version info are compiled
from `winres/` into `cmd/snip4win/rsrc_windows_<arch>.syso`, which is not
committed. `run.sh` and `release.sh` generate it. The manifest asks for the
scale of each screen ("per monitor v2"), so a snip and the places of the
windows are in the real pixels of every screen.

    go test ./...
    ./run.sh

`run.sh` builds `snip4win.exe` and runs it with Wine. Wine has its own
`%APPDATA%`, so the settings there are kept apart from a real install.
`SNIP4WIN_THEME=dark ./run.sh` shows the dark colours. Wine draws the menu bar
itself, always white, and has no dark menus and scrollbars. `./run.sh --demo`
opens with a made-up snip, see "Command line".

`./screenshot.sh` makes the picture in this readme, with `--demo`
in Wine and the title bar of Windows 11 drawn around it.

Under Wine snip4win snips the programs that run in the same Wine desktop, for
example with `wine explorer /desktop=test,1280x800 snip4win.exe` and `wine
explorer /desktop=test,1280x800 notepad`.

The icon is `winres/icon.svg`. After changing it, run `go run ./tools/genicon`
(needs Inkscape) to render the PNG files next to it. The icons of the toolbar
are [Fluent UI System Icons](https://github.com/microsoft/fluentui-system-icons)
(MIT), in `internal/icons/svg`.

## Release

    ./release.sh          # 0.1.0 -> 0.1.1 (build, the default)
    ./release.sh minor    # 0.1.1 -> 0.2.0
    ./release.sh major    # 0.2.0 -> 1.0.0
    ./release.sh msi      # only build the MSI of the current version

`release.sh` needs a clean working tree. It raises the version in
`winres/winres.json` (`file_version`, as `major.minor.build.revision`; the
revision goes up on every release), runs the tests, builds
`dist/snip4win-<version>-amd64.msi`, the portable
`dist/snip4win-<version>-amd64.exe` and `dist/snip4win-<version>-arm64.exe` and
`dist/SHA256SUMS`, commits and pushes the version bump and creates the GitHub
release with those four files. wixl cannot build an arm64 MSI, so arm64 is only
a portable exe. Besides the build tools above it needs the GitHub CLI (`gh`).
The installer is defined in `installer/snip4win.wxs`. `release.sh` signs the
exes and the MSI with [ssctl](https://github.com/mevdschee/simplysign-go) and
the Certum certificate in SimplySign; run `ssctl login` first and log in with a
token from the SimplySign mobile app. SimplySign Desktop is not needed.

## Layout

- `internal/snip`: the snip. The picture and what is drawn on it, with undo
  and redo (`snip.go`), how a line, a box and a free-form snip become pixels
  (`raster.go`), and PNG, JPEG and the bitmap of the clipboard (`encode.go`).
  No user interface, tested on any platform.
- `internal/screen`: copying the screens and listing the windows. Windows
  only.
- `internal/ui`: the window. `app.go` the window, its commands and taking a
  snip, `toolbar.go` the toolbar, `canvas.go` the snip and drawing on it with
  the mouse, `overlay.go` marking what to snip, `files.go` saving,
  `clipboard.go` copying, `edit.go` opening paint4win, `dialogs.go` the
  options, `theme.go` light and dark, `draw.go` pictures and icons, `demo.go`
  the made-up snip of `--demo`.
- `internal/icons`: the icons of the toolbar, drawn from SVG at the size that
  the screen asks for.
- `internal/config`, `internal/update`: settings and the update check.

## License

MIT, see [LICENSE](LICENSE).

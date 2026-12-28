---
title: Files
order: 3
keywords: [view, text, bytes, hex, log, follow, tail, search, large]
screens: [viewer, viewer/found, viewer/search, viewer/go]
---
# Moving in a file

- The arrow keys, {page.up} and {page.down} scroll. {first} and {last} go to the start and the end.
- {viewer.go} asks for a place in a form: a share such as `50%`, a byte such as `4096` or an address such as `0x1000`. {save} goes there, and a place past the end is the last byte. A text that is no place is refused under the field. {back} closes the form.
- qfiles reads only the part on the screen and some of the file around it. A file of any size opens at once.

# Text and bytes

- {edit} opens the file in the editor. What the editor cannot take shows here.
- Text shows in the colours of its language. What is no text shows as bytes with their address. {viewer.hex} changes between the two.
- {viewer.wrap} wraps long lines and {viewer.numbers} shows line numbers. In a large file they show only as far as you have scrolled from its start.
- Control characters never reach your terminal. They show as text, such as `\x1b`.
- {info} shows size, time, rights and owner.

# Pictures

- PNG, JPEG, GIF and WebP files show as a picture, told by their content and not by their name. Of an animated GIF the first frame shows, and a JPEG is turned as its camera recorded.
- A picture needs a terminal that draws pictures, such as one that knows Kitty, iTerm2 or Sixel images, and pictures switched on in the settings. Without both, format and size in pixels show above the bytes.
- {viewer.hex} changes between the picture and the bytes. A picture that loads can be stopped with {back}.
- The preview beside a list shows the picture too. On another host it loads only small pictures by itself. For a larger one, open the file.
- A picture above 40 million pixels or 32 MiB is not shown.

# Searching

- {search} asks for the text in a form that holds the last search. {save} searches from the top of the screen on, in the whole file, and an empty text ends the search. Upper and lower case are the same.
- A match is marked in the text and the view goes to it. Where there is none, a message says so.
- {viewer.next} and {viewer.prev} go to the next and the previous match. {back} stops a search that takes too long.

# Logs

- {viewer.follow} goes to the end and shows what is added. If you scroll up, the screen stays there until you go back to the end.
- If a log is cut or replaced, the new file shows from then on.

# Open a page in Mardo

Mardo is a free, open source browser for pages served as markdown. A link of this form opens a page in it, on macOS, Windows, Linux, iPhone, iPad and Android:

```
https://mardo.henryvandenbroek.com/open.html?url=ADDRESS
```

`ADDRESS` is the address of the page with its special characters escaped, for example `https%3A%2F%2Fexample.com%2Fnotes.md`. The page tries to start Mardo, and shows the address, a button to try again and a link to download Mardo if it is not installed.

Where a link is allowed to start an app, the link can also be written for the app directly:

```
mardo://open?url=ADDRESS
```

Only web addresses (`http` and `https`) open. A link shows a page, as if its address had been typed; it cannot open a file or do anything else.

[Download Mardo](https://github.com/hbroek/mardo/releases/latest) · [About Mardo](index.md)

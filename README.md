# Quote Follow-Up Dates for Traefik

A small middleware plugin for freelancers and small studios who send quotes
from a site they host themselves.

You set the date a quote was sent. The plugin works out the three follow-up
dates used in a simple Day 2 / Day 5 / Day 9 routine, then:

- adds them as `X-Follow-Up-Day-2`, `X-Follow-Up-Day-5` and
  `X-Follow-Up-Day-9` response headers on your site, and
- serves the three follow-up messages as plain text on a path you choose
  (default `/quote-follow-up`), ready to copy into an email or chat.

Everything runs locally in Traefik. The plugin makes no network requests,
does not read request bodies, and does not store anything.

## Configuration

Static configuration:

    experimental:
      plugins:
        quote-follow-up:
          moduleName: github.com/faasss/traefik-quote-follow-up
          version: v0.1.0

Dynamic configuration:

    http:
      middlewares:
        quote-follow-up:
          plugin:
            quote-follow-up:
              quoteDate: '2026-12-18'
              clientName: 'Alex'
              projectName: 'Logo refresh'
              path: '/quote-follow-up'

`quoteDate` uses `YYYY-MM-DD`. `clientName`, `projectName` and `path` are
optional. The date and names above are examples.

If `quoteDate` is empty or not a valid date, requests pass through unchanged
and no headers are added.

## What the text page returns

    Quote sent: 2026-12-18
    Day 2 follow-up: 2026-12-20
    Day 5 follow-up: 2026-12-23
    Day 9 follow-up: 2026-12-27

    Day 2
    Hi Alex, just checking the quote for Logo refresh landed okay.
    Happy to walk through any part of it.

    Day 5
    Hi Alex, following up on the quote for Logo refresh.
    If the scope or timing needs adjusting, tell me what would work better.

    Day 9
    Hi Alex, last check-in from me on Logo refresh.
    If now is not the right time, no problem at all. Just say the word
    and I will close the loop on my side.

## Notes

Traefik plugin support is an experimental feature. Test on a staging
instance before using it on a production site.

More free tools for quotes, invoices and client follow-up:
https://faasss.github.io/faasss/tools/

A ready-made pack with the same follow-up routine, scripts and trackers:
https://faasss.gumroad.com/l/ghjuw

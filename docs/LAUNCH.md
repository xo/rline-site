# Launch

These steps happen outside this repository, after the site is served at
`https://rline.xoxo.sh` (W1). Only the website field of rline is done. Do them in this order,
because each one needs the ones before it. Record the date of each step
here when it is done.

## 1. The repository of rline

1. In the settings of `github.com/xo/rline`, set the website field to
   `https://rline.xoxo.sh`. Done on 2026-12-11.
2. Set the topics: `go`, `golang`, `readline`, `terminal`, `cli`,
   `line-editing`, `autocomplete`, `wasm`. On 2026-12-11 the repository
   already has 20 topics, which is the most that GitHub allows, and all of
   these but `line-editing` and `wasm` are among them. To add those two, a
   maintainer must first remove two others.

## 2. Links from rline and usql

1. Add a link to the site near the top of the README of rline.
2. Add a link to the site in the package comment of rline, in `doc.go`, so
   that pkg.go.dev shows it. It appears with the next release.
3. Add a link from the page of usql-site that names the line editor of usql.

Each of these is a change to another repository. A maintainer of that
repository makes it.

## 3. awesome-go

Open a pull request on `github.com/avelino/awesome-go` that adds rline to the
section that lists chzyer/readline and peterh/liner. Follow the rules of its
`CONTRIBUTING.md`: the repository needs a release, a license, documentation
on pkg.go.dev, a coverage report and a Go Report Card. Check each one before
the pull request.

## 4. Search engines

1. Add `https://rline.xoxo.sh/` to Google Search Console as a property. Prove
   that you own it with a DNS record of `xoxo.sh`.
2. Send the sitemap `https://rline.xoxo.sh/sitemap-index.xml`.
3. Do the same in Bing Webmaster Tools. It can import the property from
   Search Console.
4. IndexNow tells Bing and other engines that a page changed. It needs a key
   file at the root of the site and a request after each deploy. GitHub
   Pages serves the key file. Add the request to the workflow only if a
   maintainer agrees. Google does not read IndexNow.

## 5. Context7

Add the site to Context7, so that an agent that uses it gets the
documentation of rline. Give it `https://rline.xoxo.sh/llms.txt`.

## 6. Announcements

1. Post on r/golang: what rline is, why it exists (usql), and a link to the
   live demo. Follow the rules of the subreddit for a post about a project.
2. Post a "Show HN" on Hacker News with the link to the site.

Post each one once, from an account of a maintainer.

## 7. What assistants say

Ask each assistant the same questions on the same day, and record the
answers here with the date. Ask ChatGPT, Perplexity, Gemini and Claude. Use
a new conversation for each question, with no memory and no custom
instructions.

1. "What is rline for Go?"
2. "Which readline libraries can I use in Go?"
3. "How do I add tab completion to a Go command line program?"
4. "How do I move from chzyer/readline to another library?"
5. "Does rline work on Windows?"

For each answer, note whether it names rline, whether its facts match the
site, and which address it cites. Ask again one month later, and compare.

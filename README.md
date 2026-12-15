# Golang 0 → 100

A road map for learning Go from zero to production. The lessons live in [docs/](docs/README.md) and are served as a [Docusaurus](https://docusaurus.io) site.

Read it online at https://nagulvali.github.io/golang-0-100/.

## Run the site locally

Needs Node.js 20 or newer.

```bash
npm install
npm start
```

The site opens at http://localhost:3000/golang-0-100/ and reloads as you edit.

Search only works in a production build:

```bash
npm run build
npm run serve
```

## Add content

Create a numbered folder with a `README.md`, such as `docs/01.basics/18.new-topic/README.md`. The sidebar takes its order from the folder number and its label from the first heading. The build fails on broken links.

# Image generation rule (user preference)

- Every decorative or photo image for this workspace (mockups, web pages, slides) is generated with ChatGPT's image model (GPT Image),
  through the local Codex CLI bundled with ChatGPT.app: `/Applications/ChatGPT.app/Contents/Resources/codex-cli/bin/codex exec`
  using the `$imagegen` skill in its default built-in `image_gen` mode.
- GPT is used ONLY to create images. Do not ask Codex/GPT to write code, edit pages, write docs, credits, plans or research.
  Kiro does all other work (prompt brief, copying files, resizing, credits, wiring images into pages).
- In the Codex prompt, say explicitly: generate and save images only, do not create or edit any other file.
- Keep image briefs in `mockup/assets/IMAGE_BRIEF.md`; no text, logos, emblems or real people in images.

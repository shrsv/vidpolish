# Narrated visualization videos: requirements

For turning a narrated recording (audio plus optional subtitles) into a video with new visuals.
These are standing requirements. Instructions for a particular video override them.

## 1. Inputs and delivery
- Keep the original narration audio. Replace the visual track.
- Never overwrite or modify the source files. Work on copies.
- If no subtitles are supplied, generate them from the audio with Whisper (e.g. `faster-whisper`) if it is
  available. If it is not, ask for subtitles or for permission to install it, and mention Whisper as the option.
  Expect corrections, so keep regeneration easy.
- Put the finished video in `~/Downloads` for review, under a new version name each round.
- Keep video, audio and other heavy media local and out of git.

## 2. Cost and iteration
- Be affordable and token-efficient. Use local, deterministic tooling (HyperFrames or an equivalent) over paid or wasteful routes.
- Expect feedback rounds. Content, timing, images, style and subtitles must each be quick to change and re-render.
- Document the tools, dependencies, asset sources and licences in a file in that video's folder.

## 3. Story and text
- The visuals must carry the narrative and mean something. No filler or random animation.
- Keep on-screen text minimal: at most one sentence per slide, preferably a short one that accentuates a point.
- The story should flow for someone watching it cold.

## 4. Research first
- Before designing, research every subject the narration mentions, thoroughly: each organisation, product,
  language, technique, example, number and claim. Build the slide list from what the research finds.
- Go to primary sources: the paper itself, the source repository, official docs and announcements.
- Verify the narration's numbers and names against them. Where a source disagrees or is more precise, keep the
  on-screen text accurate and tell the reviewer.
- Note who is behind each idea (authors, founders, creators, award winners) and find their photos.

## 5. Show real things
- Real-world material is the default, used as much as possible: screenshots, excerpts, documents, photographs,
  logos, illustrations, diagrams and animations. Text-only or generic card slides are the exception.
- Material must be authentic and vetted.
- Show the actual thing being talked about. A process or tool: its real screens. A queue or backlog: a long real list.
  A paper or report: its pages, with the cited numbers highlighted.
- Screenshot the real pages: product sites, playgrounds, repositories, the relevant lines of source code,
  pull requests, blog posts. Crop to the part being discussed, keep it legible, highlight the key lines and
  show where it came from. Remove cookie banners and chat widgets.
- When the narration walks through an example, run it with the real tool where practical and show its real output.
- People make a video interesting. Show the faces of people relevant to the ideas (originators, authors,
  founders, award winners, historical figures) as often as the story allows, with name and role.
  Use a photo only when the source ties it to that person; skip avatars that are not portraits.
- Where it builds credibility, show the organisation's logo and name and the project name prominently,
  more than once and long enough to register.
- Respect exclusions. If a person, group or document is declared off limits, do not show or name it,
  and do not mine it for content. Research the narration's topics instead.

## 6. Visual style
- Choose a theme that suits the subject, drawing on its own world (culture, era, artwork, brand).
- Take colour palettes and styles from reliable, established sources. No invented random palettes.
- Tasteful and vibrant.
- Add decorative graphics and artwork from good sources, preferably openly licensed.
- Keep icons and illustrations consistent by drawing from as few sources as possible.

## 7. Layout
- Put every slide on a grid.
- Left and right margins must match.
- Elements stay inside their containers and the frame.
- No overlapping or awkwardly aligned elements. Check every slide, including the first.

## 8. Motion
- Animate properly, with enough energy to hold the viewer's interest.
- The main content is the focus. Nothing else may compete with its animation.
- No flicker. Viewers disliked it. Elements must not blink, vanish and return, or flash. Prefer keeping them
  in place and drawing attention with a change of colour and a traced border (or similarly steady effects)
  when the narration reaches them. Use soft cross-fades between slides.
- Check the rendered video for blinks over its whole length, not only still frames taken after animations end.

## 9. Subtitles
- TikTok-style, at the bottom, following the narration word by word.
- Keep them calm. A bright highlight box or popping words distract when the content above is also moving.
  This replaces the earlier liking for a popping, coloured active word.
- When the caption style is in question, offer 2 or 3 variations to choose from.

---

## Practices that helped (suggestions, not requirements)
- Hold all slide content in one data file, with timing tied to spoken words.
- Fix the grid up front: margins, columns, a title row, a content band and a reserved subtitle band.
- Run an automated check for overlap, margins and overflow, then look at one still of every slide before a full render.
- Render the animation without subtitles and burn them in afterwards, so caption changes need no re-render.
- Keep a credits file. CC BY and BY-SA images need attribution when published.
- Before delivery, list the claims, quotes, stand-in images and licences the reviewer should check.
- Show items already in full colour if their cue falls within about a second of the slide starting, so they do not
  dim and re-brighten across the cross-fade.
- Check that captions render in the intended font; libass falls back silently when given a variable font.

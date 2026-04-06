# Lessons: Voice UX Fixes (2026-04-06)

1. **SpeechRecognition.onresult must separate isFinal from interim results** — concatenating all results causes snowball duplication where previous text keeps getting re-appended with each new interim result.

2. **TTS stops at "1." because it interprets it as end of sentence** — convert numbered lists before passing text to SpeechSynthesis (e.g., "1." becomes "Point 1,").

3. **Markdown tables must be converted to natural speech** — strip pipe/dash formatting and read as "Row N: header is value" rather than just stripping the table markup entirely.

4. **GSI popup mode breaks on mobile** — use FedCM (`use_fedcm_for_prompt`) for native credential picker. Without it, Safari ITP and mobile browsers show a white page after the popup closes.

5. **t() returns the key string when translation is missing** — the return value is truthy, so `t('key') || 'fallback'` never hits the fallback. Use explicit check against the key or hardcode universal labels that don't need translation.

6. **SVG QR code can be downloaded as PNG via Canvas API** — render SVG to canvas with 3x scale for retina quality, then `canvas.toDataURL('image/png')` for the download link.

7. **Voice transcript state must be cleared separately from input state on send** — otherwise stale transcript leaks back into the input via useEffect sync that watches the transcript variable.

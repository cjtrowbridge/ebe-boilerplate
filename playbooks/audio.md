# Add sound effects, ambience or music

Use for recording, synthesis, compression or playback. Decide what the listener should recognize, when the source should sound, and how it stops. Record the source, license, edits and reproducible encoding settings next to the asset.

For a short cue, generate a small envelope or retain a crisp transient. For ambience, crossfade a loop and listen through several repeats in its scene. Stream long music, dispose of the old stream on skip, and keep one transport owner if multiple controls operate it. A useful tabletop-radio audition is mono Opus at 24 kHz and 32 kb/s with a 110 Hz high-pass and 5.5 kHz low-pass. Compare this with the master at matched loudness. Keep the treatment only if it preserves or improves the intended character.

The [procedural cue recipe](../examples/audio/README.md) includes a reproducible source and size check. Use the fork’s existing audio context. Keep mute and volume independent from visual intensity. Test silent start if specified, entering and leaving the audible scene, pause/resume position, track boundaries and focus loss. Listen on representative speakers. Record listening results separately from tests that only measured a nonzero signal.

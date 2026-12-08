# A compact bell cue

Generate a quarter-second, mono 22.05 kHz cue from a sine plus a quiet overtone with an attack and exponential decay. The source is the recipe. From this folder run `python3 cue.py` to write `bell.wav` in the working directory. Listen to the attack, tail and silence between repeated cues. Change the overtone or envelope and compare at matched loudness. To audition smaller encodings in a fork, encode this same master, record the byte sizes and check the actual output device. Ship only the selected representation.

"""Generate an original mono cue, 5512 samples, without dependencies."""
import math
import struct
import wave

with wave.open("bell.wav", "wb") as out:
    out.setparams((1, 2, 22050, 0, "NONE", "not compressed"))
    samples = bytearray()
    for i in range(5512):
        time = i / 22050
        tone = math.sin(math.tau*660*time) + 0.22*math.sin(math.tau*1320*time)
        gain = min(1, time*250) * math.exp(-24*time) * min(1, (5511-i)/100)
        samples.extend(struct.pack("<h", round(20000*tone*gain)))
    out.writeframes(samples)

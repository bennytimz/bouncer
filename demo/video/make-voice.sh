#!/usr/bin/env bash
# Voice-over for the demo video, with edge-tts (free neural voices).
# Needs edge-tts on PATH: pipx install edge-tts
#
#   bash demo/video/make-voice.sh samples        # one clip per candidate voice
#   VOICE=en-US-AriaNeural bash demo/video/make-voice.sh   # every scene
#
# Writes demo/video/samples/<voice>.mp3 or demo/video/audio/NN-scene.mp3.
set -euo pipefail
cd "$(dirname "$0")"
command -v edge-tts >/dev/null || { echo "edge-tts not found: pipx install edge-tts" >&2; exit 1; }

RATE=${RATE:--4%}     # a little slower than default reads better over a screen recording
PITCH=${PITCH:-+0Hz}

if [ "${1:-}" = samples ]; then
  mkdir -p samples
  # Scene 4 has the key line and the numbers: the hardest test for a voice.
  text="$(cat vo/01-noticeboard.txt) $(cat vo/04-proof.txt)"
  for v in ${VOICES:-en-US-AriaNeural en-US-JennyNeural en-US-AvaNeural}; do
    edge-tts --voice "$v" --rate="$RATE" --pitch="$PITCH" --text "$text" --write-media "samples/$v.mp3"
    echo "samples/$v.mp3"
  done
  exit 0
fi

VOICE=${VOICE:?set VOICE, e.g. VOICE=en-US-AriaNeural}
mkdir -p audio
for f in vo/*.txt; do
  out="audio/$(basename "$f" .txt).mp3"
  edge-tts --voice "$VOICE" --rate="$RATE" --pitch="$PITCH" --file "$f" --write-media "$out"
  echo "$out"
done
echo "$VOICE rate $RATE pitch $PITCH" > audio/VOICE.txt

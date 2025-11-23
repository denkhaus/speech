# Speech Text-to-Speech Application

A high-quality text-to-speech CLI application with file playback support.

Based on [supertone-inc/supertonic](https://github.com/supertone-inc/supertonic.git)

## Installation

```bash
go install github.com/denkhaus/speech/cmd/speech@latest
```

## Core Commands

### Text-to-Speech

**Speak text directly:**
```bash
speech "Hello, world!"
```

**Speak from files:**
```bash
# Text files
speech --file document.txt
speech -f notes.txt

# Markdown files
speech --file README.md
```

### Dependencies Management

**Install dependencies:**
```bash
speech deps install
```

**Check dependencies:**
```bash
speech deps check
```

## Voice Options

**Change voice style:**
```bash
# Built-in voices
speech --voice-style M1 "Hello"      # Male voice 1
speech --voice-style M2 "Hello"      # Male voice 2
speech --voice-style F1 "Hello"      # Female voice 1
speech --voice-style F2 "Hello"      # Female voice 2

# Custom voice file
speech --voice-style /path/to/voice.json "Hello"
```

**Adjust speech speed:**
```bash
speech --speed 1.2 "Faster speech"   # 1.2x faster
speech --speed 0.8 "Slower speech"   # 0.8x slower
```

## Advanced Options

**Use GPU acceleration:**
```bash
speech --use-gpu "Hello, world!"
```

**Custom model directory:**
```bash
speech --onnx-dir /path/to/models "Hello"
```

**Adjust synthesis quality:**
```bash
speech --total-step 10 "Higher quality"  # More steps = better quality
```

## Supported File Formats

- `.txt` - Plain text files
- `.md` - Markdown files (read with formatting intact)

## Examples

```bash
# Basic usage
speech "Welcome to the speech application"

# File playback
speech --file README.txt
speech -f changelog.md

# Custom voice and speed
speech --voice-style F1 --speed 1.1 "Quick introduction"

# High quality synthesis
speech --total-step 8 --use-gpu "Premium quality speech"
```

## Environment Variables

```bash
export SPEECH_VOICE_STYLE=F1           # Default voice
export SPEECH_SPEED=1.1                # Default speed
export SPEECH_USE_GPU=true              # Enable GPU
export SPEECH_ONNX_DIR=/custom/models   # Model directory
export SPEECH_LOG_LEVEL=debug           # Log verbosity
```

## Help

```bash
speech --help
speech deps --help
```
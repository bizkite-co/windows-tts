import os
import sys
import asyncio
import hashlib
import subprocess
import time
import edge_tts
from datetime import datetime

# Logging and Cache setup in user home config folder for portability
USER_CONFIG_DIR = os.path.expanduser("~/.config/windows-tts")
LOG_FILE = os.path.join(USER_CONFIG_DIR, "debug.log")
CACHE_DIR = os.path.join(USER_CONFIG_DIR, "audio_cache")

os.makedirs(USER_CONFIG_DIR, exist_ok=True)
os.makedirs(CACHE_DIR, exist_ok=True)

def log(message):
    # Log rotation: If file > 1MB, clear it
    if os.path.exists(LOG_FILE) and os.path.getsize(LOG_FILE) > 1024 * 1024:
        with open(LOG_FILE, "w", encoding="utf-8") as f:
            f.write(f"--- Log Rotated at {datetime.now()} ---\n")
            
    with open(LOG_FILE, "a", encoding="utf-8") as f:
        f.write(f"{datetime.now()}: {message}\n")

async def amain(text) -> None:
    start_time = time.time()
    text_len = len(text)
    text_hash = hashlib.md5(text.encode('utf-8')).hexdigest()
    cache_path = os.path.join(CACHE_DIR, f"{text_hash}.mp3")
    
    VOICE = "en-US-AndrewNeural"

    # 1. Check if it's already in the cache
    if os.path.exists(cache_path):
        log(f"METRIC: Cache HIT | Length: {text_len} chars | Hash: {text_hash}")
        play_start = time.time()
        subprocess.run(["ffplay", "-nodisp", "-autoexit", cache_path], 
                       capture_output=True, text=True)
        play_end = time.time()
        log(f"METRIC: Playback Finished (Cached) | Total Time: {play_end - start_time:.3f}s | Playback Time: {play_end - play_start:.3f}s")
        return

    log(f"METRIC: Cache MISS | Length: {text_len} chars | Hash: {text_hash} | Streaming TTS...")
    
    first_chunk_time = None
    try:
        communicate = edge_tts.Communicate(text, VOICE)
        
        # 2. Start ffplay reading from stdin for zero-latency streaming
        player = await asyncio.create_subprocess_exec(
            "ffplay", "-nodisp", "-autoexit", "-",
            stdin=subprocess.PIPE,
            stderr=subprocess.DEVNULL,
            stdout=subprocess.DEVNULL
        )
        
        with open(cache_path, "wb") as cache_file:
            async for chunk in communicate.stream():
                if chunk["type"] == "audio":
                    data = chunk["data"]
                    if first_chunk_time is None:
                        first_chunk_time = time.time()
                        latency = first_chunk_time - start_time
                        log(f"METRIC: First Audio Chunk Received | Latency: {latency:.3f}s")
                    try:
                        player.stdin.write(data)
                        await player.stdin.drain()
                        cache_file.write(data)
                    except (BrokenPipeError, ConnectionResetError):
                        log("METRIC: ffplay pipe closed early (user probably stopped playback).")
                        break
        
        stream_end_time = time.time()
        log(f"METRIC: Streaming Finished | Duration: {stream_end_time - start_time:.3f}s")
        
        if player.stdin:
            player.stdin.close()
            
        await player.wait()
        play_end_time = time.time()
        log(f"METRIC: Playback Finished | Total Time: {play_end_time - start_time:.3f}s | Playback Duration: {play_end_time - (first_chunk_time or start_time):.3f}s")
            
    except Exception as e:
        log(f"METRIC: Exception in amain: {str(e)}")
        # If streaming fails, we might have a partial file, so clean it up
        if os.path.exists(cache_path):
            try:
                os.unlink(cache_path)
            except Exception:
                pass

def main():
    if len(sys.argv) < 2:
        sys.exit(1)
    
    input_arg = sys.argv[1]
    
    if os.path.isfile(input_arg):
        try:
            with open(input_arg, "r", encoding="utf-8") as f:
                text_to_read = f.read()
        except Exception as e:
            log(f"Error reading file {input_arg}: {e}")
            sys.exit(1)
    else:
        text_to_read = input_arg

    if text_to_read.strip():
        asyncio.run(amain(text_to_read))

if __name__ == "__main__":
    main()

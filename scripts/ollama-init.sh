#!/bin/sh
set -e

# Start ollama server in background
ollama serve &
SERVER_PID=$!

# Wait for server to be ready
echo "Waiting for Ollama to start..."
until curl -s http://localhost:11434/api/tags > /dev/null 2>&1; do
  sleep 2
done

# Pull model if not already present
MODEL="${OLLAMA_MODEL:-llama3.2}"
echo "Pulling model: $MODEL"
ollama pull "$MODEL"

echo "Ollama ready with model $MODEL"

# Wait for server process
wait $SERVER_PID

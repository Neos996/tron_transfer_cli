#!/bin/bash

echo "🔨 Building Tron CLI..."
echo ""

# Build for current platform
CGO_ENABLED=0 go build -o tron-cli main.go

if [ $? -eq 0 ]; then
    echo "✅ Build successful!"
    echo ""
    ls -lh tron-cli
    echo ""
    echo "Run: ./tron-cli --help"
else
    echo "❌ Build failed!"
    exit 1
fi

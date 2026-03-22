#!/bin/bash
# Initialize Git repository for DeepProbe project

echo "Initializing Git repository..."
git init

echo ""
echo "Adding remote origin..."
git remote add origin https://github.com/cn-maul/deepprobe.git

echo ""
echo "Adding all files..."
git add .

echo ""
echo "Creating initial commit..."
git commit -m "Initial commit: DeepProbe v0.1.0 MVP

- Complete system detection tool for AI Agents
- 7 core probe modules: host, os, cpu, memory, disk, network, runtime
- Cross-platform support: Windows and Linux
- JSON and Text output formats
- Privacy-first design with automatic data masking
- Concurrent execution with timeout control
- Comprehensive error handling and exit codes

Project: https://github.com/cn-maul/deepprobe"

echo ""
echo "========================================"
echo "Git repository initialized successfully!"
echo "========================================"
echo ""
echo "Next steps:"
echo "1. Review the commit: git log -1"
echo "2. Push to GitHub: git push -u origin main"
echo ""
echo "Note: If your default branch is 'master' instead of 'main', use:"
echo "      git branch -M master"
echo "      git push -u origin master"
echo ""

#!/bin/bash

# Build the Go binary
echo "Building gcursor..."
go build -o gcursor

# Check if build was successful
if [ $? -ne 0 ]; then
    echo "Error building gcursor. Please make sure Go is installed."
    exit 1
fi

# Move the binary to a location in PATH
echo "Installing gcursor globally..."
sudo mv gcursor /usr/local/bin/
if [ $? -ne 0 ]; then
    echo "Error installing gcursor. Make sure you have sudo privileges."
    exit 1
fi

# Make it executable
sudo chmod +x /usr/local/bin/gcursor

echo "✅ gcursor has been installed successfully!"
echo "You can now use 'gcursor config' to set up your API key"
echo "Then use 'gcursor start' to start a session"
echo "In a session, use 'gg <prompt>' to interact with Claude AI"

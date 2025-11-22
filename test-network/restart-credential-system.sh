#!/bin/bash

echo "🔄 RESTARTING CREDENTIAL SYSTEM"
echo "================================"

# Stop network
./network.sh down

# Start network
./network.sh up createChannel -c mychannel

# Deploy credential system
./network.sh deployCC -ccn credential -ccp ../chaincode/credential-system/ -ccl javascript

echo "✅ CREDENTIAL SYSTEM RESTARTED!"
echo "Run: ./demo-credential-system.sh to test"

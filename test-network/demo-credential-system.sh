#!/bin/bash

echo "🎯 CREDENTIAL SYSTEM DEMO"
echo "=========================="

export PATH=${PWD}/../bin:$PATH
export FABRIC_CFG_PATH=$PWD/../config/
export CORE_PEER_TLS_ENABLED=true
export CORE_PEER_LOCALMSPID="Org1MSP"
export CORE_PEER_TLS_ROOTCERT_FILE=${PWD}/organizations/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt
export CORE_PEER_MSPCONFIGPATH=${PWD}/organizations/peerOrganizations/org1.example.com/users/Admin@org1.example.com/msp
export CORE_PEER_ADDRESS=localhost:7051

echo "📊 SYSTEM STATUS:"
peer chaincode query -C mychannel -n credential -c '{"function":"ping","Args":[]}'

echo ""
echo "👤 USER CREDENTIALS VIEW:"
echo "All credentials in system:"
peer chaincode query -C mychannel -n credential -c '{"function":"getAllCredentials","Args":[]}'

echo ""
echo "🔍 VERIFICATION EXAMPLES:"
echo "Verifying CRED001:"
peer chaincode query -C mychannel -n credential -c '{"function":"verifyCredential","Args":["CRED001"]}'

echo ""
echo "Verifying CRED1001:"
peer chaincode query -C mychannel -n credential -c '{"function":"verifyCredential","Args":["CRED1001"]}'

echo ""
echo "✅ DEMO COMPLETE!"
echo "Your credential system is LIVE and USER-ACCESSIBLE!"

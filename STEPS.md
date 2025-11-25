# 📜 Blockchain-Based Document Verification System  
**Built with Hyperledger Fabric & Go Chaincode**

This project implements a **permissioned blockchain-based document verification system** using **Hyperledger Fabric**.  
It allows trusted organizations to **issue, verify, revoke, and query documents** securely on a distributed ledger.

---

## 🚀 Problem Statement

Traditional document verification systems are:
- Centralized  
- Easy to tamper with  
- Slow to verify  
- Not transparent  

This project solves that using **blockchain** to create:
- 🔒 Tamper-proof records
- ✅ Transparent verification
- 👥 Role-based access
- ♾️ Permanent data history

---

## 🏗️ System Architecture

| Organization | Role |
|-------------|------|
| **Org1 (University)** | Issues documents |
| **Org2 (Government)** | Verifies & revokes documents |
| **Orderer** | Adds transactions to blockchain |
| **Hyperledger Fabric** | Blockchain network |
| **Chaincode (Go)** | Smart contract logic |

- **Channel Name:** `mychannel`  
- **Chaincode Name:** `basic`

---

## 📦 Features

- ✅ Issue document (Org1 only)
- ✅ Verify document (Org2 only)
- ✅ Revoke document (Org2 only)
- ✅ Get document by ID
- ✅ Get all documents
- ✅ MSP (role-based) access control
- ✅ Immutable & traceable data

---

## ⚙️ Technologies Used

- Hyperledger Fabric
- Docker & Docker Compose
- Go (Chaincode)
- Bash scripting
- Git & GitHub
- Ubuntu / Linux

---

## 📁 Project Structure

```text
fabrics-block/
│
├── asset-transfer-basic/
│   └── chaincode-go/
│       └── chaincode/
│           └── smartcontract.go
│
├── test-network/
│   ├── network.sh
│   ├── setpeer.sh
│   ├── setpeer2.sh
│   └── organizations/
│
└── README.md
✅ Complete Setup & Execution Steps
1️⃣ Go to test-network
bash
Copy code
cd ~/fabrics-block/test-network
2️⃣ Stop any running network
bash
Copy code
./network.sh down
docker system prune -f
3️⃣ Start the network & create channel
bash
Copy code
./network.sh up createChannel -ca
This will:

Start Orderer, Org1, Org2 peers

Create channel mychannel

Join both organizations

4️⃣ Deploy Chaincode
bash
Copy code
./network.sh deployCC \
  -ccn basic \
  -ccp ../asset-transfer-basic/chaincode-go \
  -ccl go
Verify deployment:

bash
Copy code
peer lifecycle chaincode querycommitted -C mychannel
🧑‍🎓 ORG 1 – ISSUE DOCUMENT
5️⃣ Switch to Org1
bash
Copy code
source setpeer.sh
echo $CORE_PEER_LOCALMSPID
You must see:

nginx
Copy code
Org1MSP
6️⃣ Issue a Document (write to blockchain)
bash
Copy code
peer chaincode invoke \
  -o localhost:7050 \
  --ordererTLSHostnameOverride orderer.example.com \
  --tls \
  --cafile "$PWD/organizations/ordererOrganizations/example.com/orderers/orderer.example.com/msp/tlscacerts/tlsca.example.com-cert.pem" \
  -C mychannel \
  -n basic \
  --peerAddresses localhost:7051 \
  --tlsRootCertFiles "$PWD/organizations/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt" \
  --peerAddresses localhost:9051 \
  --tlsRootCertFiles "$PWD/organizations/peerOrganizations/org2.example.com/peers/peer0.org2.example.com/tls/ca.crt" \
  -c "{\"Args\":[\"IssueDocument\",\"DOC1001\",\"hash1\",\"cid1\",\"hash2\",\"Degree Certificate\",\"Issued by Org1\"]}"
✅ Output:

lua
Copy code
Chaincode invoke successful. result: status:200
7️⃣ Query the document
bash
Copy code
peer chaincode query \
  -C mychannel \
  -n basic \
  -c "{\"Args\":[\"GetDocument\",\"DOC1001\"]}"
Status will be:

json
Copy code
"status": "pending",
"issuerOrg": "Org1MSP"
🧑‍⚖ ORG 2 – VERIFY DOCUMENT
8️⃣ Switch to Org2
bash
Copy code
source setpeer2.sh
echo $CORE_PEER_LOCALMSPID
You must see:

nginx
Copy code
Org2MSP
9️⃣ Verify the document
bash
Copy code
peer chaincode invoke \
  -o localhost:7050 \
  --ordererTLSHostnameOverride orderer.example.com \
  --tls \
  --cafile "$PWD/organizations/ordererOrganizations/example.com/orderers/orderer.example.com/msp/tlscacerts/tlsca.example.com-cert.pem" \
  -C mychannel \
  -n basic \
  --peerAddresses localhost:7051 \
  --tlsRootCertFiles "$PWD/organizations/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt" \
  --peerAddresses localhost:9051 \
  --tlsRootCertFiles "$PWD/organizations/peerOrganizations/org2.example.com/peers/peer0.org2.example.com/tls/ca.crt" \
  -c "{\"Args\":[\"VerifyDocument\",\"DOC1001\",\"Verified by Government Authority\"]}"
✅ Result:

lua
Copy code
Chaincode invoke successful. result: status:200
🔍 Final Verification
bash
Copy code
peer chaincode query \
  -C mychannel \
  -n basic \
  -c "{\"Args\":[\"GetDocument\",\"DOC1001\"]}"
Final status:

json
Copy code
"status": "verified",
"issuerOrg": "Org1MSP",
"verifierOrg": "Org2MSP"
🎉 Document successfully verified on Blockchain

🧪 Extra Commands
Get all documents
bash
Copy code
peer chaincode query \
  -C mychannel \
  -n basic \
  -c "{\"Args\":[\"GetAllDocuments\"]}"
Revoke document
bash
Copy code
peer chaincode invoke \
  -C mychannel \
  -n basic \
  -c "{\"Args\":[\"RevokeDocument\",\"DOC1001\",\"Invalid / Fake document\"]}"
🌟 Future Enhancements
Web Interface for verification

QR Code based scanning

IPFS document storage

Admin dashboard

Mobile app

👨‍💻 Developer
Name: Sanjay M & Antro Brennon XS
Project: Blockchain-Based Document Verification System
Technology: Hyperledger Fabric & Go

yaml
Copy code

### ✅ Just do this:

1. Create file: `README.md`
2. Paste all the above text
3. Save

Done ✅

---

If you want now, I can also give you:

✅ **Project Abstract**  
✅ **Architecture Diagram (Image)**  
✅ **Flowchart**  
✅ **PPT slide content**

Just reply: **“Next: Abstract”** or **“Next: Diagram”** 🚀
package chaincode

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

// -----------------------------------------------------------------------------
//  DATA MODEL
// -----------------------------------------------------------------------------

type Document struct {
	DocumentID  string `json:"documentId"`
	StudentHash string `json:"studentHash"`
	DocHash     string `json:"docHash"`
	CID         string `json:"cid"`
	Type        string `json:"type"`
	IssuerOrg   string `json:"issuerOrg"`
	VerifierOrg string `json:"verifierOrg"`
	Status      string `json:"status"`
	CreatedAt   string `json:"createdAt"`
	VerifiedAt  string `json:"verifiedAt"`
	Remarks     string `json:"remarks"`
}

// -----------------------------------------------------------------------------
//  SMART CONTRACT
// -----------------------------------------------------------------------------

type SmartContract struct {
	contractapi.Contract
}

// -----------------------------------------------------------------------------
//  HELPERS
// -----------------------------------------------------------------------------

func (s *SmartContract) getTimestamp(ctx contractapi.TransactionContextInterface) (string, error) {
	ts, err := ctx.GetStub().GetTxTimestamp()
	if err != nil {
		return "", err
	}
	t := time.Unix(ts.Seconds, int64(ts.Nanos)).UTC()
	return t.Format(time.RFC3339), nil
}

func (s *SmartContract) getStateKey(id string) string {
	return "doc:" + id
}

func (s *SmartContract) getMSP(ctx contractapi.TransactionContextInterface) (string, error) {
	id, err := ctx.GetClientIdentity().GetMSPID()
	if err != nil {
		return "", errors.New("failed to read MSPID")
	}
	return id, nil
}

// -----------------------------------------------------------------------------
//  ISSUE DOCUMENT (Org1MSP ONLY)
// -----------------------------------------------------------------------------

func (s *SmartContract) IssueDocument(
	ctx contractapi.TransactionContextInterface,
	documentID string,
	studentHash string,
	cid string,
	docHash string,
	docType string,
	metadata string,
) error {

	msp, err := s.getMSP(ctx)
	if err != nil {
		return err
	}
	if msp != "Org1MSP" {
		return fmt.Errorf("permission denied: only Org1MSP can issue, got %s", msp)
	}

	if studentHash == "" || docHash == "" || cid == "" || documentID == "" {
		return errors.New("missing required fields")
	}

	key := s.getStateKey(documentID)

	existing, err := ctx.GetStub().GetState(key)
	if err != nil {
		return err
	}
	if existing != nil {
		return fmt.Errorf("document %s already exists", documentID)
	}

	ts, err := s.getTimestamp(ctx)
	if err != nil {
		return err
	}

	doc := Document{
		DocumentID:  documentID,
		StudentHash: studentHash,
		CID:         cid,
		DocHash:     docHash,
		Type:        docType,
		Status:      "pending",
		IssuerOrg:   "Org1MSP",
		VerifierOrg: "",
		CreatedAt:   ts,
		VerifiedAt:  "",
		Remarks:     metadata,
	}

	data, err := json.Marshal(doc)
	if err != nil {
		return err
	}

	if err := ctx.GetStub().PutState(key, data); err != nil {
		return err
	}

	return nil
}

// -----------------------------------------------------------------------------
//  VERIFY DOCUMENT (Org2MSP ONLY)
// -----------------------------------------------------------------------------

func (s *SmartContract) VerifyDocument(
	ctx contractapi.TransactionContextInterface,
	documentID string,
	remarks string,
) error {

	msp, err := s.getMSP(ctx)
	if err != nil {
		return err
	}
	if msp != "Org2MSP" {
		return fmt.Errorf("permission denied: only Org2MSP can verify, got %s", msp)
	}

	key := s.getStateKey(documentID)
	data, err := ctx.GetStub().GetState(key)
	if err != nil {
		return err
	}
	if data == nil {
		return fmt.Errorf("document %s not found", documentID)
	}

	var doc Document
	if err := json.Unmarshal(data, &doc); err != nil {
		return err
	}

	if doc.Status != "pending" {
		return fmt.Errorf("cannot verify document in state: %s", doc.Status)
	}

	ts, err := s.getTimestamp(ctx)
	if err != nil {
		return err
	}

	doc.Status = "verified"
	doc.VerifierOrg = "Org2MSP"
	doc.VerifiedAt = ts
	doc.Remarks = remarks

	newData, err := json.Marshal(doc)
	if err != nil {
		return err
	}

	if err := ctx.GetStub().PutState(key, newData); err != nil {
		return err
	}

	return nil
}

// -----------------------------------------------------------------------------
//  REVOKE DOCUMENT (Org2MSP ONLY)
// -----------------------------------------------------------------------------

func (s *SmartContract) RevokeDocument(
	ctx contractapi.TransactionContextInterface,
	documentID string,
	reason string,
) error {

	msp, err := s.getMSP(ctx)
	if err != nil {
		return err
	}
	if msp != "Org2MSP" {
		return fmt.Errorf("permission denied: only Org2MSP can revoke, got %s", msp)
	}

	key := s.getStateKey(documentID)
	data, err := ctx.GetStub().GetState(key)
	if err != nil {
		return err
	}
	if data == nil {
		return fmt.Errorf("document %s not found", documentID)
	}

	var doc Document
	if err := json.Unmarshal(data, &doc); err != nil {
		return err
	}

	if doc.Status == "revoked" {
		return fmt.Errorf("document %s already revoked", documentID)
	}

	doc.Status = "revoked"
	doc.Remarks = reason

	newData, err := json.Marshal(doc)
	if err != nil {
		return err
	}

	if err := ctx.GetStub().PutState(key, newData); err != nil {
		return err
	}

	return nil
}

// -----------------------------------------------------------------------------
//  GET DOCUMENT
// -----------------------------------------------------------------------------

func (s *SmartContract) GetDocument(
	ctx contractapi.TransactionContextInterface,
	documentID string,
) (*Document, error) {

	key := s.getStateKey(documentID)
	data, err := ctx.GetStub().GetState(key)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, fmt.Errorf("document %s not found", documentID)
	}

	var doc Document
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}

	return &doc, nil
}

// -----------------------------------------------------------------------------
//  LIST ALL DOCUMENTS
// -----------------------------------------------------------------------------

func (s *SmartContract) GetAllDocuments(ctx contractapi.TransactionContextInterface) ([]*Document, error) {

	resultsIterator, err := ctx.GetStub().GetStateByRange("doc:", "doc;")
	if err != nil {
		return nil, err
	}
	defer resultsIterator.Close()

	var documents []*Document

	for resultsIterator.HasNext() {
		queryResponse, err := resultsIterator.Next()
		if err != nil {
			return nil, err
		}

		var doc Document
		if err := json.Unmarshal(queryResponse.Value, &doc); err != nil {
			continue
		}

		documents = append(documents, &doc)
	}

	return documents, nil
}

// -----------------------------------------------------------------------------
//  INIT (Required by Fabric)
// -----------------------------------------------------------------------------

func (s *SmartContract) InitLedger(ctx contractapi.TransactionContextInterface) error {
	return nil
}

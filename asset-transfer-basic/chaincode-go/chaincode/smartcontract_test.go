package chaincode

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"chaincode/mocks"
	"github.com/hyperledger/fabric-protos-go-apiv2/ledger/queryresult"
)

func newMockContext() (*mocks.TransactionContext, *mocks.ChaincodeStub, *mocks.ClientIdentity) {
	ctx := new(mocks.TransactionContext)
	stub := new(mocks.ChaincodeStub)
	ci := new(mocks.ClientIdentity)

	ctx.On("GetStub").Return(stub)
	ctx.On("GetClientIdentity").Return(ci)

	return ctx, stub, ci
}

//
// -----------------------------------------------------------------------------
//  ISSUE DOCUMENT
// -----------------------------------------------------------------------------
//

func TestIssueDocument_Success(t *testing.T) {
	contract := new(SmartContract)
	ctx, stub, ci := newMockContext()

	ci.On("GetMSPID").Return("OrgAAMSP", nil)
	stub.On("GetState", "doc:doc1").Return(nil, nil)
	stub.On("GetTxTimestamp").Return(mocks.NewMockTimestamp(), nil)

	stub.On("CreateCompositeKey", "doc~student", []string{"sh1", "doc1"}).
		Return("doc~student~sh1~doc1", nil)

	stub.On("CreateCompositeKey", "doc~org", []string{"OrgAA", "doc1"}).
		Return("doc~org~OrgAA~doc1", nil)

	stub.On("PutState", "doc:doc1", mock.Anything).Return(nil)
	stub.On("PutState", "doc~student~sh1~doc1", []byte{0}).Return(nil)
	stub.On("PutState", "doc~org~OrgAA~doc1", []byte{0}).Return(nil)
	stub.On("SetEvent", "DocumentIssued", mock.Anything).Return(nil)

	err := contract.IssueDocument(ctx, "doc1", "sh1", "CID123", "HASH123", "marksheet", "metadata")
	require.NoError(t, err)
}

func TestIssueDocument_WrongMSP(t *testing.T) {
	contract := new(SmartContract)
	ctx, _, ci := newMockContext()

	ci.On("GetMSPID").Return("OtherMSP", nil)

	err := contract.IssueDocument(ctx, "doc1", "sh1", "CID", "HASH", "type", "meta")
	require.Error(t, err)
}

func TestIssueDocument_Duplicate(t *testing.T) {
	contract := new(SmartContract)
	ctx, stub, ci := newMockContext()

	ci.On("GetMSPID").Return("OrgAAMSP", nil)
	stub.On("GetState", "doc:doc1").Return([]byte("exists"), nil)

	err := contract.IssueDocument(ctx, "doc1", "sh1", "CID", "HASH", "marksheet", "meta")
	require.Error(t, err)
}

//
// -----------------------------------------------------------------------------
//  VERIFY DOCUMENT
// -----------------------------------------------------------------------------
//

func TestVerifyDocument_Success(t *testing.T) {
	contract := new(SmartContract)
	ctx, stub, ci := newMockContext()

	ci.On("GetMSPID").Return("OrgABMSP", nil)

	doc := Document{
		DocumentID: "doc1",
		Status:     "pending",
	}
	docBytes, _ := json.Marshal(doc)

	stub.On("GetState", "doc:doc1").Return(docBytes, nil)
	stub.On("GetTxTimestamp").Return(mocks.NewMockTimestamp(), nil)
	stub.On("PutState", "doc:doc1", mock.Anything).Return(nil)
	stub.On("SetEvent", "DocumentVerified", mock.Anything).Return(nil)

	err := contract.VerifyDocument(ctx, "doc1", "verified ok")
	require.NoError(t, err)
}

func TestVerifyDocument_WrongMSP(t *testing.T) {
	contract := new(SmartContract)
	ctx, _, ci := newMockContext()

	ci.On("GetMSPID").Return("OrgAAMSP", nil)

	err := contract.VerifyDocument(ctx, "doc1", "x")
	require.Error(t, err)
}

func TestVerifyDocument_InvalidState(t *testing.T) {
	contract := new(SmartContract)
	ctx, stub, ci := newMockContext()

	ci.On("GetMSPID").Return("OrgABMSP", nil)

	doc := Document{DocumentID: "doc1", Status: "verified"}
	b, _ := json.Marshal(doc)

	stub.On("GetState", "doc:doc1").Return(b, nil)

	err := contract.VerifyDocument(ctx, "doc1", "x")
	require.Error(t, err)
}

//
// -----------------------------------------------------------------------------
//  REVOKE DOCUMENT
// -----------------------------------------------------------------------------
//

func TestRevokeDocument_Success(t *testing.T) {
	contract := new(SmartContract)
	ctx, stub, ci := newMockContext()

	ci.On("GetMSPID").Return("OrgAAMSP", nil)

	doc := Document{DocumentID: "doc1", Status: "verified"}
	b, _ := json.Marshal(doc)

	stub.On("GetState", "doc:doc1").Return(b, nil)
	stub.On("PutState", "doc:doc1", mock.Anything).Return(nil)
	stub.On("SetEvent", "DocumentRevoked", mock.Anything).Return(nil)

	err := contract.RevokeDocument(ctx, "doc1", "fraud detected")
	require.NoError(t, err)
}

func TestRevokeDocument_WrongMSP(t *testing.T) {
	contract := new(SmartContract)
	ctx, _, ci := newMockContext()

	ci.On("GetMSPID").Return("OrgABMSP", nil)

	err := contract.RevokeDocument(ctx, "doc1", "bad")
	require.Error(t, err)
}

func TestRevokeDocument_AlreadyRevoked(t *testing.T) {
	contract := new(SmartContract)
	ctx, stub, ci := newMockContext()

	ci.On("GetMSPID").Return("OrgAAMSP", nil)

	doc := Document{DocumentID: "doc1", Status: "revoked"}
	b, _ := json.Marshal(doc)

	stub.On("GetState", "doc:doc1").Return(b, nil)

	err := contract.RevokeDocument(ctx, "doc1", "again?")
	require.Error(t, err)
}

//
// -----------------------------------------------------------------------------
//  GET DOCUMENT
// -----------------------------------------------------------------------------
//

func TestGetDocument_Success(t *testing.T) {
	contract := new(SmartContract)
	ctx, stub, _ := newMockContext()

	doc := Document{DocumentID: "doc1"}
	b, _ := json.Marshal(doc)

	stub.On("GetState", "doc:doc1").Return(b, nil)

	out, err := contract.GetDocument(ctx, "doc1")
	require.NoError(t, err)
	require.Equal(t, "doc1", out.DocumentID)
}

func TestGetDocument_NotFound(t *testing.T) {
	contract := new(SmartContract)
	ctx, stub, _ := newMockContext()

	stub.On("GetState", "doc:doc1").Return(nil, nil)

	_, err := contract.GetDocument(ctx, "doc1")
	require.Error(t, err)
}

//
// -----------------------------------------------------------------------------
//  QUERY BY STUDENT
// -----------------------------------------------------------------------------
//

func TestQueryDocsByStudent_Success(t *testing.T) {
	contract := new(SmartContract)
	ctx, stub, _ := newMockContext()

	iter := new(mocks.StateQueryIterator)

	stub.On("GetStateByPartialCompositeKey", "doc~student", []string{"sh1"}).Return(iter, nil)

	iter.On("HasNext").Return(true).Once()
	iter.On("HasNext").Return(false).Once()

	kv := &queryresult.KV{Key: "doc~student~sh1~doc1", Value: []byte{0}}
	iter.On("Next").Return(kv, nil)

	stub.On("SplitCompositeKey", "doc~student~sh1~doc1").Return(
		"doc~student", []string{"sh1", "doc1"}, nil,
	)

	doc := Document{DocumentID: "doc1"}
	b, _ := json.Marshal(doc)

	stub.On("GetState", "doc:doc1").Return(b, nil)
	iter.On("Close").Return(nil)

	out, err := contract.QueryDocsByStudent(ctx, "sh1")
	require.NoError(t, err)
	require.Len(t, out, 1)
	require.Equal(t, "doc1", out[0].DocumentID)
}

func TestQueryDocsByStudent_Error(t *testing.T) {
	contract := new(SmartContract)
	ctx, stub, _ := newMockContext()

	iter := new(mocks.StateQueryIterator)
	stub.On("GetStateByPartialCompositeKey", "doc~student", []string{"sh1"}).Return(iter, nil)

	iter.On("HasNext").Return(true)
	iter.On("Next").Return(nil, errors.New("boom"))

	_, err := contract.QueryDocsByStudent(ctx, "sh1")
	require.Error(t, err)
}

//
// -----------------------------------------------------------------------------
//  GET ALL DOCUMENTS
// -----------------------------------------------------------------------------
//

func TestGetAllDocuments_Success(t *testing.T) {
	contract := new(SmartContract)
	ctx, stub, _ := newMockContext()

	iter := new(mocks.StateQueryIterator)

	doc := Document{DocumentID: "doc1"}
	b, _ := json.Marshal(doc)

	iter.On("HasNext").Return(true).Once()
	iter.On("HasNext").Return(false).Once()
	iter.On("Next").Return(&queryresult.KV{
		Key:   "doc:doc1",
		Value: b,
	}, nil)
	iter.On("Close").Return(nil)

	stub.On("GetStateByRange", "", "").Return(iter, nil)

	all, err := contract.GetAllDocuments(ctx)
	require.NoError(t, err)
	require.Len(t, all, 1)
	require.Equal(t, "doc1", all[0].DocumentID)
}

func TestGetAllDocuments_IteratorError(t *testing.T) {
	contract := new(SmartContract)
	ctx, stub, _ := newMockContext()

	iter := new(mocks.StateQueryIterator)
	iter.On("HasNext").Return(true)
	iter.On("Next").Return(nil, errors.New("boom"))

	stub.On("GetStateByRange", "", "").Return(iter, nil)

	_, err := contract.GetAllDocuments(ctx)
	require.Error(t, err)
}

func TestGetAllDocuments_RangeError(t *testing.T) {
	contract := new(SmartContract)
	ctx, stub, _ := newMockContext()

	stub.On("GetStateByRange", "", "").Return(nil, errors.New("range fail"))

	_, err := contract.GetAllDocuments(ctx)
	require.Error(t, err)
}

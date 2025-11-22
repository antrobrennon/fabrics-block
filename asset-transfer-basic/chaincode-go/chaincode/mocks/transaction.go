package mocks

import (
	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
	"github.com/stretchr/testify/mock"
)

type TransactionContext struct {
	mock.Mock
}

func (t *TransactionContext) GetStub() contractapi.ChaincodeStubInterface {
	args := t.Called()
	return args.Get(0).(contractapi.ChaincodeStubInterface)
}

func (t *TransactionContext) GetClientIdentity() contractapi.ClientIdentity {
	args := t.Called()
	return args.Get(0).(contractapi.ClientIdentity)
}

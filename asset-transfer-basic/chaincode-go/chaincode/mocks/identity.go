package mocks

import (
	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
	"github.com/stretchr/testify/mock"
)

type ClientIdentity struct {
	mock.Mock
}

func (c *ClientIdentity) GetID() (string, error) {
	args := c.Called()
	return args.String(0), args.Error(1)
}

func (c *ClientIdentity) GetMSPID() (string, error) {
	args := c.Called()
	return args.String(0), args.Error(1)
}

func (c *ClientIdentity) GetAttributeValue(attr string) (string, bool, error) {
	args := c.Called(attr)
	return args.String(0), args.Bool(1), args.Error(2)
}

var _ contractapi.ClientIdentity = (*ClientIdentity)(nil)

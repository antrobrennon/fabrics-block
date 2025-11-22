package mocks

import (
	"github.com/hyperledger/fabric-protos-go-apiv2/ledger/queryresult"
	"github.com/stretchr/testify/mock"
)

type StateQueryIterator struct {
	mock.Mock
}

func (i *StateQueryIterator) HasNext() bool {
	args := i.Called()
	return args.Bool(0)
}

func (i *StateQueryIterator) Next() (*queryresult.KV, error) {
	args := i.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*queryresult.KV), args.Error(1)
}

func (i *StateQueryIterator) Close() error {
	args := i.Called()
	return args.Error(0)
}

type StateQueryIteratorInterface interface {
	HasNext() bool
	Next() (*queryresult.KV, error)
	Close() error
}

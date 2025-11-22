package mocks

import (
	"github.com/hyperledger/fabric-protos-go-apiv2/ledger/queryresult"
	"github.com/hyperledger/fabric-protos-go-apiv2/peer"
	"github.com/stretchr/testify/mock"
)

type ChaincodeStub struct {
	mock.Mock
}

func (s *ChaincodeStub) GetState(key string) ([]byte, error) {
	args := s.Called(key)
	return args.Get(0).([]byte), args.Error(1)
}

func (s *ChaincodeStub) PutState(key string, value []byte) error {
	args := s.Called(key, value)
	return args.Error(0)
}

func (s *ChaincodeStub) DelState(key string) error {
	args := s.Called(key)
	return args.Error(0)
}

func (s *ChaincodeStub) GetTxTimestamp() (*peer.Timestamp, error) {
	args := s.Called()
	return args.Get(0).(*peer.Timestamp), args.Error(1)
}

func (s *ChaincodeStub) SetEvent(evt string, payload []byte) error {
	args := s.Called(evt, payload)
	return args.Error(0)
}

func (s *ChaincodeStub) CreateCompositeKey(obj string, parts []string) (string, error) {
	args := s.Called(obj, parts)
	return args.String(0), args.Error(1)
}

func (s *ChaincodeStub) SplitCompositeKey(key string) (string, []string, error) {
	args := s.Called(key)
	return args.String(0), args.Get(1).([]string), args.Error(2)
}

func (s *ChaincodeStub) GetStateByPartialCompositeKey(obj string, attrs []string) (StateQueryIteratorInterface, error) {
	args := s.Called(obj, attrs)
	return args.Get(0).(StateQueryIteratorInterface), args.Error(1)
}

func (s *ChaincodeStub) GetStateByRange(start, end string) (StateQueryIteratorInterface, error) {
	args := s.Called(start, end)
	return args.Get(0).(StateQueryIteratorInterface), args.Error(1)
}

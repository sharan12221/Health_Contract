package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

type SmartContract struct {
	contractapi.Contract
}

type MedicalRecord struct {
	RecordID           string            `json:"recordID"`
	PatientID          string            `json:"patientID"`
	DataHash           string            `json:"dataHash"`
	AuthorizedParties  map[string]int64  `json:"authorizedParties"` // HospitalID -> ExpiryTimestamp
}

func getClientID(ctx contractapi.TransactionContextInterface) (string, error) {
	clientID, err := ctx.GetClientIdentity().GetID()
	if err != nil {
		return "", fmt.Errorf("failed to get client identity: %v", err)
	}
	return clientID, nil
}

// ==============================
// Create Medical Record
// ==============================
func (s *SmartContract) CreateMedicalRecord(ctx contractapi.TransactionContextInterface,
	recordID string,
	dataHash string) error {

	exists, err := ctx.GetStub().GetState(recordID)
	if err != nil {
		return err
	}
	if exists != nil {
		return fmt.Errorf("medical record %s already exists", recordID)
	}

	patientID, err := getClientID(ctx)
	if err != nil {
		return err
	}

	record := MedicalRecord{
		RecordID:          recordID,
		PatientID:         patientID,
		DataHash:          dataHash,
		AuthorizedParties: make(map[string]int64),
	}

	recordBytes, _ := json.Marshal(record)
	return ctx.GetStub().PutState(recordID, recordBytes)
}

// ==============================
// Grant Access Function
// ==============================
func (s *SmartContract) GrantAccess(ctx contractapi.TransactionContextInterface,
	recordID string,
	hospitalID string,
	durationInMinutes string) error {

	recordBytes, err := ctx.GetStub().GetState(recordID)
	if err != nil || recordBytes == nil {
		return fmt.Errorf("medical record not found")
	}

	var record MedicalRecord
	_ = json.Unmarshal(recordBytes, &record)

	// Only patient (owner) can grant access
	clientID, err := getClientID(ctx)
	if err != nil {
		return err
	}
	if clientID != record.PatientID {
		return fmt.Errorf("access denied: only patient can grant access")
	}

	duration, err := strconv.ParseInt(durationInMinutes, 10, 64)
	if err != nil {
		return fmt.Errorf("invalid duration")
	}

	expiryTime := time.Now().Add(time.Minute * time.Duration(duration)).Unix()

	record.AuthorizedParties[hospitalID] = expiryTime

	updatedBytes, _ := json.Marshal(record)
	return ctx.GetStub().PutState(recordID, updatedBytes)
}

// ==============================
// Query Record Function
// ==============================
func (s *SmartContract) QueryRecord(ctx contractapi.TransactionContextInterface,
	recordID string,
	hospitalID string) (string, error) {

	recordBytes, err := ctx.GetStub().GetState(recordID)
	if err != nil || recordBytes == nil {
		return "", fmt.Errorf("medical record not found")
	}

	var record MedicalRecord
	_ = json.Unmarshal(recordBytes, &record)

	expiry, authorized := record.AuthorizedParties[hospitalID]
	if !authorized {
		return "", fmt.Errorf("hospital not authorized")
	}

	if time.Now().Unix() > expiry {
		return "", fmt.Errorf("access expired")
	}

	return record.DataHash, nil
}

func main() {
	chaincode, err := contractapi.NewChaincode(new(SmartContract))
	if err != nil {
		panic(fmt.Sprintf("error creating chaincode: %v", err))
	}

	if err := chaincode.Start(); err != nil {
		panic(fmt.Sprintf("error starting chaincode: %v", err))
	}
}

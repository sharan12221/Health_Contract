## Clone repo and Install Fabric Binarye's fron fabric Documentation & Go to the test-network path
## Start network
cd fabric-samples/test-network
./network.sh up -ca -s couchdb

## Create Channel
./network.sh up createChannel

## Deploy Chaincode     
./network.sh deployCC -ccn basic -ccp  <path of the chaincode folder> -ccl go
eg,
<!--./network.sh deployCC -ccn basic -ccp  ../../../Health_Contract -ccl go-->

## Export Paths Of Org1's
export PATH=${PWD}/../bin:$PATH
export FABRIC_CFG_PATH=$PWD/../config/
export CORE_PEER_TLS_ENABLED=true
export CORE_PEER_LOCALMSPID="Org1MSP"
export CORE_PEER_TLS_ROOTCERT_FILE=${PWD}/organizations/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt
export CORE_PEER_MSPCONFIGPATH=${PWD}/organizations/peerOrganizations/org1.example.com/users/Admin@org1.example.com/msp
export CORE_PEER_ADDRESS=localhost:7051

## Create Medical Record
peer chaincode invoke -o localhost:7050 --ordererTLSHostnameOverride orderer.example.com --tls --cafile "${PWD}/organizations/ordererOrganizations/example.com/orderers/orderer.example.com/msp/tlscacerts/tlsca.example.com-cert.pem" -C mychannel -n basic --peerAddresses localhost:7051 --tlsRootCertFiles "${PWD}/organizations/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt" --peerAddresses localhost:9051 --tlsRootCertFiles "${PWD}/organizations/peerOrganizations/org2.example.com/peers/peer0.org2.example.com/tls/ca.crt" -c '{"function":"CreateMedicalRecord","Args":["101", "0x245354534534"]}'

## Grant Access For Record
peer chaincode invoke -o localhost:7050 --ordererTLSHostnameOverride orderer.example.com --tls --cafile "${PWD}/organizations/ordererOrganizations/example.com/orderers/orderer.example.com/msp/tlscacerts/tlsca.example.com-cert.pem" -C mychannel -n basic --peerAddresses localhost:7051 --tlsRootCertFiles "${PWD}/organizations/peerOrganizations/org1.example.com/peers/peer0.org1.example.com/tls/ca.crt" --peerAddresses localhost:9051 --tlsRootCertFiles "${PWD}/organizations/peerOrganizations/org2.example.com/peers/peer0.org2.example.com/tls/ca.crt" -c '{"function":"GrantAccess","Args":["101", "Hosp_101", "2"]}'

## Query For record 
peer chaincode query -C mychannel -n basic -c '{"Args":["QueryRecord", "101", "Hosp_101"]}'

## Try Query After 2 Admin
peer chaincode query -C mychannel -n basic -c '{"Args":["QueryRecord", "101", "Hosp_101"]}'

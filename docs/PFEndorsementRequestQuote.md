# PFEndorsementRequestQuote

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**AccountNumber** | Pointer to **string** |  | [optional] 
**AgreementId** | **string** | This denotes the agreementId received in check endorsement API. | 
**MerchantReference** | **string** |  | 
**Policies** | [**[]PFEndorsementRequestQuotePoliciesInner**](PFEndorsementRequestQuotePoliciesInner.md) |  | 
**Details** | Pointer to [**PFEndorsementRequestQuoteDetails**](PFEndorsementRequestQuoteDetails.md) |  | [optional] 
**Insured** | Pointer to [**PFEndorsementRequestQuoteInsured**](PFEndorsementRequestQuoteInsured.md) |  | [optional] 
**Agent** | Pointer to [**PFEndorsementRequestQuoteAgent**](PFEndorsementRequestQuoteAgent.md) |  | [optional] 
**Communication** | Pointer to [**PFEndorsementRequestQuoteCommunication**](PFEndorsementRequestQuoteCommunication.md) |  | [optional] 

## Methods

### NewPFEndorsementRequestQuote

`func NewPFEndorsementRequestQuote(agreementId string, merchantReference string, policies []PFEndorsementRequestQuotePoliciesInner, ) *PFEndorsementRequestQuote`

NewPFEndorsementRequestQuote instantiates a new PFEndorsementRequestQuote object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPFEndorsementRequestQuoteWithDefaults

`func NewPFEndorsementRequestQuoteWithDefaults() *PFEndorsementRequestQuote`

NewPFEndorsementRequestQuoteWithDefaults instantiates a new PFEndorsementRequestQuote object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetAccountNumber

`func (o *PFEndorsementRequestQuote) GetAccountNumber() string`

GetAccountNumber returns the AccountNumber field if non-nil, zero value otherwise.

### GetAccountNumberOk

`func (o *PFEndorsementRequestQuote) GetAccountNumberOk() (*string, bool)`

GetAccountNumberOk returns a tuple with the AccountNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountNumber

`func (o *PFEndorsementRequestQuote) SetAccountNumber(v string)`

SetAccountNumber sets AccountNumber field to given value.

### HasAccountNumber

`func (o *PFEndorsementRequestQuote) HasAccountNumber() bool`

HasAccountNumber returns a boolean if a field has been set.

### GetAgreementId

`func (o *PFEndorsementRequestQuote) GetAgreementId() string`

GetAgreementId returns the AgreementId field if non-nil, zero value otherwise.

### GetAgreementIdOk

`func (o *PFEndorsementRequestQuote) GetAgreementIdOk() (*string, bool)`

GetAgreementIdOk returns a tuple with the AgreementId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgreementId

`func (o *PFEndorsementRequestQuote) SetAgreementId(v string)`

SetAgreementId sets AgreementId field to given value.


### GetMerchantReference

`func (o *PFEndorsementRequestQuote) GetMerchantReference() string`

GetMerchantReference returns the MerchantReference field if non-nil, zero value otherwise.

### GetMerchantReferenceOk

`func (o *PFEndorsementRequestQuote) GetMerchantReferenceOk() (*string, bool)`

GetMerchantReferenceOk returns a tuple with the MerchantReference field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMerchantReference

`func (o *PFEndorsementRequestQuote) SetMerchantReference(v string)`

SetMerchantReference sets MerchantReference field to given value.


### GetPolicies

`func (o *PFEndorsementRequestQuote) GetPolicies() []PFEndorsementRequestQuotePoliciesInner`

GetPolicies returns the Policies field if non-nil, zero value otherwise.

### GetPoliciesOk

`func (o *PFEndorsementRequestQuote) GetPoliciesOk() (*[]PFEndorsementRequestQuotePoliciesInner, bool)`

GetPoliciesOk returns a tuple with the Policies field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPolicies

`func (o *PFEndorsementRequestQuote) SetPolicies(v []PFEndorsementRequestQuotePoliciesInner)`

SetPolicies sets Policies field to given value.


### GetDetails

`func (o *PFEndorsementRequestQuote) GetDetails() PFEndorsementRequestQuoteDetails`

GetDetails returns the Details field if non-nil, zero value otherwise.

### GetDetailsOk

`func (o *PFEndorsementRequestQuote) GetDetailsOk() (*PFEndorsementRequestQuoteDetails, bool)`

GetDetailsOk returns a tuple with the Details field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDetails

`func (o *PFEndorsementRequestQuote) SetDetails(v PFEndorsementRequestQuoteDetails)`

SetDetails sets Details field to given value.

### HasDetails

`func (o *PFEndorsementRequestQuote) HasDetails() bool`

HasDetails returns a boolean if a field has been set.

### GetInsured

`func (o *PFEndorsementRequestQuote) GetInsured() PFEndorsementRequestQuoteInsured`

GetInsured returns the Insured field if non-nil, zero value otherwise.

### GetInsuredOk

`func (o *PFEndorsementRequestQuote) GetInsuredOk() (*PFEndorsementRequestQuoteInsured, bool)`

GetInsuredOk returns a tuple with the Insured field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInsured

`func (o *PFEndorsementRequestQuote) SetInsured(v PFEndorsementRequestQuoteInsured)`

SetInsured sets Insured field to given value.

### HasInsured

`func (o *PFEndorsementRequestQuote) HasInsured() bool`

HasInsured returns a boolean if a field has been set.

### GetAgent

`func (o *PFEndorsementRequestQuote) GetAgent() PFEndorsementRequestQuoteAgent`

GetAgent returns the Agent field if non-nil, zero value otherwise.

### GetAgentOk

`func (o *PFEndorsementRequestQuote) GetAgentOk() (*PFEndorsementRequestQuoteAgent, bool)`

GetAgentOk returns a tuple with the Agent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAgent

`func (o *PFEndorsementRequestQuote) SetAgent(v PFEndorsementRequestQuoteAgent)`

SetAgent sets Agent field to given value.

### HasAgent

`func (o *PFEndorsementRequestQuote) HasAgent() bool`

HasAgent returns a boolean if a field has been set.

### GetCommunication

`func (o *PFEndorsementRequestQuote) GetCommunication() PFEndorsementRequestQuoteCommunication`

GetCommunication returns the Communication field if non-nil, zero value otherwise.

### GetCommunicationOk

`func (o *PFEndorsementRequestQuote) GetCommunicationOk() (*PFEndorsementRequestQuoteCommunication, bool)`

GetCommunicationOk returns a tuple with the Communication field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommunication

`func (o *PFEndorsementRequestQuote) SetCommunication(v PFEndorsementRequestQuoteCommunication)`

SetCommunication sets Communication field to given value.

### HasCommunication

`func (o *PFEndorsementRequestQuote) HasCommunication() bool`

HasCommunication returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



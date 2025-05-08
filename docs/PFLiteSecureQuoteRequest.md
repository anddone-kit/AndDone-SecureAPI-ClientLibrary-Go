# PFLiteSecureQuoteRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MerchantId** | **string** |  | 
**BrokerFee** | Pointer to **float32** |  | [optional] 
**Merchant** | [**PFLiteSecureQuoteRequestMerchant**](PFLiteSecureQuoteRequestMerchant.md) |  | 
**Insured** | [**PFLiteSecureQuoteRequestInsured**](PFLiteSecureQuoteRequestInsured.md) |  | 
**Program** | [**PFLiteSecureQuoteRequestProgram**](PFLiteSecureQuoteRequestProgram.md) |  | 
**Policies** | [**[]PFLiteSecureQuoteRequestPoliciesInner**](PFLiteSecureQuoteRequestPoliciesInner.md) |  | 

## Methods

### NewPFLiteSecureQuoteRequest

`func NewPFLiteSecureQuoteRequest(merchantId string, merchant PFLiteSecureQuoteRequestMerchant, insured PFLiteSecureQuoteRequestInsured, program PFLiteSecureQuoteRequestProgram, policies []PFLiteSecureQuoteRequestPoliciesInner, ) *PFLiteSecureQuoteRequest`

NewPFLiteSecureQuoteRequest instantiates a new PFLiteSecureQuoteRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPFLiteSecureQuoteRequestWithDefaults

`func NewPFLiteSecureQuoteRequestWithDefaults() *PFLiteSecureQuoteRequest`

NewPFLiteSecureQuoteRequestWithDefaults instantiates a new PFLiteSecureQuoteRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMerchantId

`func (o *PFLiteSecureQuoteRequest) GetMerchantId() string`

GetMerchantId returns the MerchantId field if non-nil, zero value otherwise.

### GetMerchantIdOk

`func (o *PFLiteSecureQuoteRequest) GetMerchantIdOk() (*string, bool)`

GetMerchantIdOk returns a tuple with the MerchantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMerchantId

`func (o *PFLiteSecureQuoteRequest) SetMerchantId(v string)`

SetMerchantId sets MerchantId field to given value.


### GetBrokerFee

`func (o *PFLiteSecureQuoteRequest) GetBrokerFee() float32`

GetBrokerFee returns the BrokerFee field if non-nil, zero value otherwise.

### GetBrokerFeeOk

`func (o *PFLiteSecureQuoteRequest) GetBrokerFeeOk() (*float32, bool)`

GetBrokerFeeOk returns a tuple with the BrokerFee field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBrokerFee

`func (o *PFLiteSecureQuoteRequest) SetBrokerFee(v float32)`

SetBrokerFee sets BrokerFee field to given value.

### HasBrokerFee

`func (o *PFLiteSecureQuoteRequest) HasBrokerFee() bool`

HasBrokerFee returns a boolean if a field has been set.

### GetMerchant

`func (o *PFLiteSecureQuoteRequest) GetMerchant() PFLiteSecureQuoteRequestMerchant`

GetMerchant returns the Merchant field if non-nil, zero value otherwise.

### GetMerchantOk

`func (o *PFLiteSecureQuoteRequest) GetMerchantOk() (*PFLiteSecureQuoteRequestMerchant, bool)`

GetMerchantOk returns a tuple with the Merchant field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMerchant

`func (o *PFLiteSecureQuoteRequest) SetMerchant(v PFLiteSecureQuoteRequestMerchant)`

SetMerchant sets Merchant field to given value.


### GetInsured

`func (o *PFLiteSecureQuoteRequest) GetInsured() PFLiteSecureQuoteRequestInsured`

GetInsured returns the Insured field if non-nil, zero value otherwise.

### GetInsuredOk

`func (o *PFLiteSecureQuoteRequest) GetInsuredOk() (*PFLiteSecureQuoteRequestInsured, bool)`

GetInsuredOk returns a tuple with the Insured field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInsured

`func (o *PFLiteSecureQuoteRequest) SetInsured(v PFLiteSecureQuoteRequestInsured)`

SetInsured sets Insured field to given value.


### GetProgram

`func (o *PFLiteSecureQuoteRequest) GetProgram() PFLiteSecureQuoteRequestProgram`

GetProgram returns the Program field if non-nil, zero value otherwise.

### GetProgramOk

`func (o *PFLiteSecureQuoteRequest) GetProgramOk() (*PFLiteSecureQuoteRequestProgram, bool)`

GetProgramOk returns a tuple with the Program field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProgram

`func (o *PFLiteSecureQuoteRequest) SetProgram(v PFLiteSecureQuoteRequestProgram)`

SetProgram sets Program field to given value.


### GetPolicies

`func (o *PFLiteSecureQuoteRequest) GetPolicies() []PFLiteSecureQuoteRequestPoliciesInner`

GetPolicies returns the Policies field if non-nil, zero value otherwise.

### GetPoliciesOk

`func (o *PFLiteSecureQuoteRequest) GetPoliciesOk() (*[]PFLiteSecureQuoteRequestPoliciesInner, bool)`

GetPoliciesOk returns a tuple with the Policies field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPolicies

`func (o *PFLiteSecureQuoteRequest) SetPolicies(v []PFLiteSecureQuoteRequestPoliciesInner)`

SetPolicies sets Policies field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



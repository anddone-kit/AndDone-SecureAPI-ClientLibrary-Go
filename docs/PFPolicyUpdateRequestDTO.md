# PFPolicyUpdateRequestDTO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**QuoteKey** | **int32** | This denotes the quote key. | 
**AccountNumber** | Pointer to **string** | This denotes the loan account number. | [optional] 
**Premium** | **float32** | This denotes the premium amount. | 
**Category** | **string** | This denotes the coverage type. | 
**NewPolicyNumber** | **string** | This denotes the new policy number. | 

## Methods

### NewPFPolicyUpdateRequestDTO

`func NewPFPolicyUpdateRequestDTO(quoteKey int32, premium float32, category string, newPolicyNumber string, ) *PFPolicyUpdateRequestDTO`

NewPFPolicyUpdateRequestDTO instantiates a new PFPolicyUpdateRequestDTO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPFPolicyUpdateRequestDTOWithDefaults

`func NewPFPolicyUpdateRequestDTOWithDefaults() *PFPolicyUpdateRequestDTO`

NewPFPolicyUpdateRequestDTOWithDefaults instantiates a new PFPolicyUpdateRequestDTO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetQuoteKey

`func (o *PFPolicyUpdateRequestDTO) GetQuoteKey() int32`

GetQuoteKey returns the QuoteKey field if non-nil, zero value otherwise.

### GetQuoteKeyOk

`func (o *PFPolicyUpdateRequestDTO) GetQuoteKeyOk() (*int32, bool)`

GetQuoteKeyOk returns a tuple with the QuoteKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuoteKey

`func (o *PFPolicyUpdateRequestDTO) SetQuoteKey(v int32)`

SetQuoteKey sets QuoteKey field to given value.


### GetAccountNumber

`func (o *PFPolicyUpdateRequestDTO) GetAccountNumber() string`

GetAccountNumber returns the AccountNumber field if non-nil, zero value otherwise.

### GetAccountNumberOk

`func (o *PFPolicyUpdateRequestDTO) GetAccountNumberOk() (*string, bool)`

GetAccountNumberOk returns a tuple with the AccountNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountNumber

`func (o *PFPolicyUpdateRequestDTO) SetAccountNumber(v string)`

SetAccountNumber sets AccountNumber field to given value.

### HasAccountNumber

`func (o *PFPolicyUpdateRequestDTO) HasAccountNumber() bool`

HasAccountNumber returns a boolean if a field has been set.

### GetPremium

`func (o *PFPolicyUpdateRequestDTO) GetPremium() float32`

GetPremium returns the Premium field if non-nil, zero value otherwise.

### GetPremiumOk

`func (o *PFPolicyUpdateRequestDTO) GetPremiumOk() (*float32, bool)`

GetPremiumOk returns a tuple with the Premium field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPremium

`func (o *PFPolicyUpdateRequestDTO) SetPremium(v float32)`

SetPremium sets Premium field to given value.


### GetCategory

`func (o *PFPolicyUpdateRequestDTO) GetCategory() string`

GetCategory returns the Category field if non-nil, zero value otherwise.

### GetCategoryOk

`func (o *PFPolicyUpdateRequestDTO) GetCategoryOk() (*string, bool)`

GetCategoryOk returns a tuple with the Category field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCategory

`func (o *PFPolicyUpdateRequestDTO) SetCategory(v string)`

SetCategory sets Category field to given value.


### GetNewPolicyNumber

`func (o *PFPolicyUpdateRequestDTO) GetNewPolicyNumber() string`

GetNewPolicyNumber returns the NewPolicyNumber field if non-nil, zero value otherwise.

### GetNewPolicyNumberOk

`func (o *PFPolicyUpdateRequestDTO) GetNewPolicyNumberOk() (*string, bool)`

GetNewPolicyNumberOk returns a tuple with the NewPolicyNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNewPolicyNumber

`func (o *PFPolicyUpdateRequestDTO) SetNewPolicyNumber(v string)`

SetNewPolicyNumber sets NewPolicyNumber field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



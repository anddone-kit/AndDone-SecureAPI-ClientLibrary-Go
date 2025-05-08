# PFRetrievePFARequestDTO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**QuoteKey** | **string** |  | 
**MerchantToken** | Pointer to **string** |  | [optional] 

## Methods

### NewPFRetrievePFARequestDTO

`func NewPFRetrievePFARequestDTO(quoteKey string, ) *PFRetrievePFARequestDTO`

NewPFRetrievePFARequestDTO instantiates a new PFRetrievePFARequestDTO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPFRetrievePFARequestDTOWithDefaults

`func NewPFRetrievePFARequestDTOWithDefaults() *PFRetrievePFARequestDTO`

NewPFRetrievePFARequestDTOWithDefaults instantiates a new PFRetrievePFARequestDTO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetQuoteKey

`func (o *PFRetrievePFARequestDTO) GetQuoteKey() string`

GetQuoteKey returns the QuoteKey field if non-nil, zero value otherwise.

### GetQuoteKeyOk

`func (o *PFRetrievePFARequestDTO) GetQuoteKeyOk() (*string, bool)`

GetQuoteKeyOk returns a tuple with the QuoteKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuoteKey

`func (o *PFRetrievePFARequestDTO) SetQuoteKey(v string)`

SetQuoteKey sets QuoteKey field to given value.


### GetMerchantToken

`func (o *PFRetrievePFARequestDTO) GetMerchantToken() string`

GetMerchantToken returns the MerchantToken field if non-nil, zero value otherwise.

### GetMerchantTokenOk

`func (o *PFRetrievePFARequestDTO) GetMerchantTokenOk() (*string, bool)`

GetMerchantTokenOk returns a tuple with the MerchantToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMerchantToken

`func (o *PFRetrievePFARequestDTO) SetMerchantToken(v string)`

SetMerchantToken sets MerchantToken field to given value.

### HasMerchantToken

`func (o *PFRetrievePFARequestDTO) HasMerchantToken() bool`

HasMerchantToken returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



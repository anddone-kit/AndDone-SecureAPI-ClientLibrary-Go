# PFQuoteBookingRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**QuoteKey** | **int32** |  | 
**MerchantToken** | Pointer to **string** |  | [optional] 

## Methods

### NewPFQuoteBookingRequest

`func NewPFQuoteBookingRequest(quoteKey int32, ) *PFQuoteBookingRequest`

NewPFQuoteBookingRequest instantiates a new PFQuoteBookingRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPFQuoteBookingRequestWithDefaults

`func NewPFQuoteBookingRequestWithDefaults() *PFQuoteBookingRequest`

NewPFQuoteBookingRequestWithDefaults instantiates a new PFQuoteBookingRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetQuoteKey

`func (o *PFQuoteBookingRequest) GetQuoteKey() int32`

GetQuoteKey returns the QuoteKey field if non-nil, zero value otherwise.

### GetQuoteKeyOk

`func (o *PFQuoteBookingRequest) GetQuoteKeyOk() (*int32, bool)`

GetQuoteKeyOk returns a tuple with the QuoteKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuoteKey

`func (o *PFQuoteBookingRequest) SetQuoteKey(v int32)`

SetQuoteKey sets QuoteKey field to given value.


### GetMerchantToken

`func (o *PFQuoteBookingRequest) GetMerchantToken() string`

GetMerchantToken returns the MerchantToken field if non-nil, zero value otherwise.

### GetMerchantTokenOk

`func (o *PFQuoteBookingRequest) GetMerchantTokenOk() (*string, bool)`

GetMerchantTokenOk returns a tuple with the MerchantToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMerchantToken

`func (o *PFQuoteBookingRequest) SetMerchantToken(v string)`

SetMerchantToken sets MerchantToken field to given value.

### HasMerchantToken

`func (o *PFQuoteBookingRequest) HasMerchantToken() bool`

HasMerchantToken returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



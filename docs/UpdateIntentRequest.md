# UpdateIntentRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PaymentIntentId** | Pointer to **string** |  | [optional] 
**QuoteKey** | Pointer to **string** |  | [optional] 
**MerchantToken** | Pointer to **string** |  | [optional] 

## Methods

### NewUpdateIntentRequest

`func NewUpdateIntentRequest() *UpdateIntentRequest`

NewUpdateIntentRequest instantiates a new UpdateIntentRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewUpdateIntentRequestWithDefaults

`func NewUpdateIntentRequestWithDefaults() *UpdateIntentRequest`

NewUpdateIntentRequestWithDefaults instantiates a new UpdateIntentRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPaymentIntentId

`func (o *UpdateIntentRequest) GetPaymentIntentId() string`

GetPaymentIntentId returns the PaymentIntentId field if non-nil, zero value otherwise.

### GetPaymentIntentIdOk

`func (o *UpdateIntentRequest) GetPaymentIntentIdOk() (*string, bool)`

GetPaymentIntentIdOk returns a tuple with the PaymentIntentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentIntentId

`func (o *UpdateIntentRequest) SetPaymentIntentId(v string)`

SetPaymentIntentId sets PaymentIntentId field to given value.

### HasPaymentIntentId

`func (o *UpdateIntentRequest) HasPaymentIntentId() bool`

HasPaymentIntentId returns a boolean if a field has been set.

### GetQuoteKey

`func (o *UpdateIntentRequest) GetQuoteKey() string`

GetQuoteKey returns the QuoteKey field if non-nil, zero value otherwise.

### GetQuoteKeyOk

`func (o *UpdateIntentRequest) GetQuoteKeyOk() (*string, bool)`

GetQuoteKeyOk returns a tuple with the QuoteKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuoteKey

`func (o *UpdateIntentRequest) SetQuoteKey(v string)`

SetQuoteKey sets QuoteKey field to given value.

### HasQuoteKey

`func (o *UpdateIntentRequest) HasQuoteKey() bool`

HasQuoteKey returns a boolean if a field has been set.

### GetMerchantToken

`func (o *UpdateIntentRequest) GetMerchantToken() string`

GetMerchantToken returns the MerchantToken field if non-nil, zero value otherwise.

### GetMerchantTokenOk

`func (o *UpdateIntentRequest) GetMerchantTokenOk() (*string, bool)`

GetMerchantTokenOk returns a tuple with the MerchantToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMerchantToken

`func (o *UpdateIntentRequest) SetMerchantToken(v string)`

SetMerchantToken sets MerchantToken field to given value.

### HasMerchantToken

`func (o *UpdateIntentRequest) HasMerchantToken() bool`

HasMerchantToken returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



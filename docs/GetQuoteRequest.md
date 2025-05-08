# GetQuoteRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PaymentIntentId** | **string** | This denotes the payment intent id. | 
**MerchantToken** | Pointer to **string** |  | [optional] 

## Methods

### NewGetQuoteRequest

`func NewGetQuoteRequest(paymentIntentId string, ) *GetQuoteRequest`

NewGetQuoteRequest instantiates a new GetQuoteRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewGetQuoteRequestWithDefaults

`func NewGetQuoteRequestWithDefaults() *GetQuoteRequest`

NewGetQuoteRequestWithDefaults instantiates a new GetQuoteRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPaymentIntentId

`func (o *GetQuoteRequest) GetPaymentIntentId() string`

GetPaymentIntentId returns the PaymentIntentId field if non-nil, zero value otherwise.

### GetPaymentIntentIdOk

`func (o *GetQuoteRequest) GetPaymentIntentIdOk() (*string, bool)`

GetPaymentIntentIdOk returns a tuple with the PaymentIntentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentIntentId

`func (o *GetQuoteRequest) SetPaymentIntentId(v string)`

SetPaymentIntentId sets PaymentIntentId field to given value.


### GetMerchantToken

`func (o *GetQuoteRequest) GetMerchantToken() string`

GetMerchantToken returns the MerchantToken field if non-nil, zero value otherwise.

### GetMerchantTokenOk

`func (o *GetQuoteRequest) GetMerchantTokenOk() (*string, bool)`

GetMerchantTokenOk returns a tuple with the MerchantToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMerchantToken

`func (o *GetQuoteRequest) SetMerchantToken(v string)`

SetMerchantToken sets MerchantToken field to given value.

### HasMerchantToken

`func (o *GetQuoteRequest) HasMerchantToken() bool`

HasMerchantToken returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



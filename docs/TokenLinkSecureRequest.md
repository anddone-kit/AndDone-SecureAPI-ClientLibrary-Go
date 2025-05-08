# TokenLinkSecureRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MerchantId** | Pointer to **string** |  | [optional] 
**Title** | **string** |  | 
**ExpireIn** | **int32** |  | 
**ExpireInUnit** | **string** |  | 
**ResponseType** | Pointer to **string** |  | [optional] 
**Intent** | [**TokenLinkSecureRequestIntent**](TokenLinkSecureRequestIntent.md) |  | 
**CallbackParameters** | Pointer to [**PaymentLinkResponseCallbackParameters**](PaymentLinkResponseCallbackParameters.md) |  | [optional] 
**Customers** | Pointer to [**[]TokenLinkSecureRequestCustomersInner**](TokenLinkSecureRequestCustomersInner.md) |  | [optional] 

## Methods

### NewTokenLinkSecureRequest

`func NewTokenLinkSecureRequest(title string, expireIn int32, expireInUnit string, intent TokenLinkSecureRequestIntent, ) *TokenLinkSecureRequest`

NewTokenLinkSecureRequest instantiates a new TokenLinkSecureRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTokenLinkSecureRequestWithDefaults

`func NewTokenLinkSecureRequestWithDefaults() *TokenLinkSecureRequest`

NewTokenLinkSecureRequestWithDefaults instantiates a new TokenLinkSecureRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMerchantId

`func (o *TokenLinkSecureRequest) GetMerchantId() string`

GetMerchantId returns the MerchantId field if non-nil, zero value otherwise.

### GetMerchantIdOk

`func (o *TokenLinkSecureRequest) GetMerchantIdOk() (*string, bool)`

GetMerchantIdOk returns a tuple with the MerchantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMerchantId

`func (o *TokenLinkSecureRequest) SetMerchantId(v string)`

SetMerchantId sets MerchantId field to given value.

### HasMerchantId

`func (o *TokenLinkSecureRequest) HasMerchantId() bool`

HasMerchantId returns a boolean if a field has been set.

### GetTitle

`func (o *TokenLinkSecureRequest) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *TokenLinkSecureRequest) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *TokenLinkSecureRequest) SetTitle(v string)`

SetTitle sets Title field to given value.


### GetExpireIn

`func (o *TokenLinkSecureRequest) GetExpireIn() int32`

GetExpireIn returns the ExpireIn field if non-nil, zero value otherwise.

### GetExpireInOk

`func (o *TokenLinkSecureRequest) GetExpireInOk() (*int32, bool)`

GetExpireInOk returns a tuple with the ExpireIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireIn

`func (o *TokenLinkSecureRequest) SetExpireIn(v int32)`

SetExpireIn sets ExpireIn field to given value.


### GetExpireInUnit

`func (o *TokenLinkSecureRequest) GetExpireInUnit() string`

GetExpireInUnit returns the ExpireInUnit field if non-nil, zero value otherwise.

### GetExpireInUnitOk

`func (o *TokenLinkSecureRequest) GetExpireInUnitOk() (*string, bool)`

GetExpireInUnitOk returns a tuple with the ExpireInUnit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireInUnit

`func (o *TokenLinkSecureRequest) SetExpireInUnit(v string)`

SetExpireInUnit sets ExpireInUnit field to given value.


### GetResponseType

`func (o *TokenLinkSecureRequest) GetResponseType() string`

GetResponseType returns the ResponseType field if non-nil, zero value otherwise.

### GetResponseTypeOk

`func (o *TokenLinkSecureRequest) GetResponseTypeOk() (*string, bool)`

GetResponseTypeOk returns a tuple with the ResponseType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseType

`func (o *TokenLinkSecureRequest) SetResponseType(v string)`

SetResponseType sets ResponseType field to given value.

### HasResponseType

`func (o *TokenLinkSecureRequest) HasResponseType() bool`

HasResponseType returns a boolean if a field has been set.

### GetIntent

`func (o *TokenLinkSecureRequest) GetIntent() TokenLinkSecureRequestIntent`

GetIntent returns the Intent field if non-nil, zero value otherwise.

### GetIntentOk

`func (o *TokenLinkSecureRequest) GetIntentOk() (*TokenLinkSecureRequestIntent, bool)`

GetIntentOk returns a tuple with the Intent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntent

`func (o *TokenLinkSecureRequest) SetIntent(v TokenLinkSecureRequestIntent)`

SetIntent sets Intent field to given value.


### GetCallbackParameters

`func (o *TokenLinkSecureRequest) GetCallbackParameters() PaymentLinkResponseCallbackParameters`

GetCallbackParameters returns the CallbackParameters field if non-nil, zero value otherwise.

### GetCallbackParametersOk

`func (o *TokenLinkSecureRequest) GetCallbackParametersOk() (*PaymentLinkResponseCallbackParameters, bool)`

GetCallbackParametersOk returns a tuple with the CallbackParameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallbackParameters

`func (o *TokenLinkSecureRequest) SetCallbackParameters(v PaymentLinkResponseCallbackParameters)`

SetCallbackParameters sets CallbackParameters field to given value.

### HasCallbackParameters

`func (o *TokenLinkSecureRequest) HasCallbackParameters() bool`

HasCallbackParameters returns a boolean if a field has been set.

### GetCustomers

`func (o *TokenLinkSecureRequest) GetCustomers() []TokenLinkSecureRequestCustomersInner`

GetCustomers returns the Customers field if non-nil, zero value otherwise.

### GetCustomersOk

`func (o *TokenLinkSecureRequest) GetCustomersOk() (*[]TokenLinkSecureRequestCustomersInner, bool)`

GetCustomersOk returns a tuple with the Customers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomers

`func (o *TokenLinkSecureRequest) SetCustomers(v []TokenLinkSecureRequestCustomersInner)`

SetCustomers sets Customers field to given value.

### HasCustomers

`func (o *TokenLinkSecureRequest) HasCustomers() bool`

HasCustomers returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



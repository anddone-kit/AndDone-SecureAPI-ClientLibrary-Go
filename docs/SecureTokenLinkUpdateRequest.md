# SecureTokenLinkUpdateRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TokenLinkId** | **string** |  | 
**ExpireIn** | **int32** |  | 
**ResponseType** | Pointer to **string** |  | [optional] 
**ExpireInUnit** | **string** |  | 
**Intent** | [**PaymentIntentResponseIntent**](PaymentIntentResponseIntent.md) |  | 
**CallBackParameters** | Pointer to [**PaymentLinkResponseCallbackParameters**](PaymentLinkResponseCallbackParameters.md) |  | [optional] 

## Methods

### NewSecureTokenLinkUpdateRequest

`func NewSecureTokenLinkUpdateRequest(tokenLinkId string, expireIn int32, expireInUnit string, intent PaymentIntentResponseIntent, ) *SecureTokenLinkUpdateRequest`

NewSecureTokenLinkUpdateRequest instantiates a new SecureTokenLinkUpdateRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecureTokenLinkUpdateRequestWithDefaults

`func NewSecureTokenLinkUpdateRequestWithDefaults() *SecureTokenLinkUpdateRequest`

NewSecureTokenLinkUpdateRequestWithDefaults instantiates a new SecureTokenLinkUpdateRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTokenLinkId

`func (o *SecureTokenLinkUpdateRequest) GetTokenLinkId() string`

GetTokenLinkId returns the TokenLinkId field if non-nil, zero value otherwise.

### GetTokenLinkIdOk

`func (o *SecureTokenLinkUpdateRequest) GetTokenLinkIdOk() (*string, bool)`

GetTokenLinkIdOk returns a tuple with the TokenLinkId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokenLinkId

`func (o *SecureTokenLinkUpdateRequest) SetTokenLinkId(v string)`

SetTokenLinkId sets TokenLinkId field to given value.


### GetExpireIn

`func (o *SecureTokenLinkUpdateRequest) GetExpireIn() int32`

GetExpireIn returns the ExpireIn field if non-nil, zero value otherwise.

### GetExpireInOk

`func (o *SecureTokenLinkUpdateRequest) GetExpireInOk() (*int32, bool)`

GetExpireInOk returns a tuple with the ExpireIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireIn

`func (o *SecureTokenLinkUpdateRequest) SetExpireIn(v int32)`

SetExpireIn sets ExpireIn field to given value.


### GetResponseType

`func (o *SecureTokenLinkUpdateRequest) GetResponseType() string`

GetResponseType returns the ResponseType field if non-nil, zero value otherwise.

### GetResponseTypeOk

`func (o *SecureTokenLinkUpdateRequest) GetResponseTypeOk() (*string, bool)`

GetResponseTypeOk returns a tuple with the ResponseType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseType

`func (o *SecureTokenLinkUpdateRequest) SetResponseType(v string)`

SetResponseType sets ResponseType field to given value.

### HasResponseType

`func (o *SecureTokenLinkUpdateRequest) HasResponseType() bool`

HasResponseType returns a boolean if a field has been set.

### GetExpireInUnit

`func (o *SecureTokenLinkUpdateRequest) GetExpireInUnit() string`

GetExpireInUnit returns the ExpireInUnit field if non-nil, zero value otherwise.

### GetExpireInUnitOk

`func (o *SecureTokenLinkUpdateRequest) GetExpireInUnitOk() (*string, bool)`

GetExpireInUnitOk returns a tuple with the ExpireInUnit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireInUnit

`func (o *SecureTokenLinkUpdateRequest) SetExpireInUnit(v string)`

SetExpireInUnit sets ExpireInUnit field to given value.


### GetIntent

`func (o *SecureTokenLinkUpdateRequest) GetIntent() PaymentIntentResponseIntent`

GetIntent returns the Intent field if non-nil, zero value otherwise.

### GetIntentOk

`func (o *SecureTokenLinkUpdateRequest) GetIntentOk() (*PaymentIntentResponseIntent, bool)`

GetIntentOk returns a tuple with the Intent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntent

`func (o *SecureTokenLinkUpdateRequest) SetIntent(v PaymentIntentResponseIntent)`

SetIntent sets Intent field to given value.


### GetCallBackParameters

`func (o *SecureTokenLinkUpdateRequest) GetCallBackParameters() PaymentLinkResponseCallbackParameters`

GetCallBackParameters returns the CallBackParameters field if non-nil, zero value otherwise.

### GetCallBackParametersOk

`func (o *SecureTokenLinkUpdateRequest) GetCallBackParametersOk() (*PaymentLinkResponseCallbackParameters, bool)`

GetCallBackParametersOk returns a tuple with the CallBackParameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallBackParameters

`func (o *SecureTokenLinkUpdateRequest) SetCallBackParameters(v PaymentLinkResponseCallbackParameters)`

SetCallBackParameters sets CallBackParameters field to given value.

### HasCallBackParameters

`func (o *SecureTokenLinkUpdateRequest) HasCallBackParameters() bool`

HasCallBackParameters returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



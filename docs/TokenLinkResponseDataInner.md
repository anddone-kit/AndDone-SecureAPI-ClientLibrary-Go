# TokenLinkResponseDataInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MerchantId** | Pointer to **string** |  | [optional] 
**TokenLinkId** | Pointer to **string** |  | [optional] 
**Title** | Pointer to **string** |  | [optional] 
**Url** | Pointer to **string** |  | [optional] 
**ExpireOn** | Pointer to **string** |  | [optional] 
**CreatedOn** | Pointer to **string** |  | [optional] 
**ModifiedOn** | Pointer to **string** |  | [optional] 
**CreatedBy** | Pointer to **string** |  | [optional] 
**ModifiedBy** | Pointer to **string** |  | [optional] 
**TokenLinkStatus** | Pointer to **string** |  | [optional] 
**ResponseType** | Pointer to **string** |  | [optional] 
**CallBackParameters** | Pointer to [**PaymentLinkResponseCallbackParameters**](PaymentLinkResponseCallbackParameters.md) |  | [optional] 
**Intent** | Pointer to [**SecureTokenLinkResponseIntent**](SecureTokenLinkResponseIntent.md) |  | [optional] 
**Customers** | Pointer to [**[]SecureTokenLinkResponseCustomersInner**](SecureTokenLinkResponseCustomersInner.md) |  | [optional] 

## Methods

### NewTokenLinkResponseDataInner

`func NewTokenLinkResponseDataInner() *TokenLinkResponseDataInner`

NewTokenLinkResponseDataInner instantiates a new TokenLinkResponseDataInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTokenLinkResponseDataInnerWithDefaults

`func NewTokenLinkResponseDataInnerWithDefaults() *TokenLinkResponseDataInner`

NewTokenLinkResponseDataInnerWithDefaults instantiates a new TokenLinkResponseDataInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMerchantId

`func (o *TokenLinkResponseDataInner) GetMerchantId() string`

GetMerchantId returns the MerchantId field if non-nil, zero value otherwise.

### GetMerchantIdOk

`func (o *TokenLinkResponseDataInner) GetMerchantIdOk() (*string, bool)`

GetMerchantIdOk returns a tuple with the MerchantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMerchantId

`func (o *TokenLinkResponseDataInner) SetMerchantId(v string)`

SetMerchantId sets MerchantId field to given value.

### HasMerchantId

`func (o *TokenLinkResponseDataInner) HasMerchantId() bool`

HasMerchantId returns a boolean if a field has been set.

### GetTokenLinkId

`func (o *TokenLinkResponseDataInner) GetTokenLinkId() string`

GetTokenLinkId returns the TokenLinkId field if non-nil, zero value otherwise.

### GetTokenLinkIdOk

`func (o *TokenLinkResponseDataInner) GetTokenLinkIdOk() (*string, bool)`

GetTokenLinkIdOk returns a tuple with the TokenLinkId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokenLinkId

`func (o *TokenLinkResponseDataInner) SetTokenLinkId(v string)`

SetTokenLinkId sets TokenLinkId field to given value.

### HasTokenLinkId

`func (o *TokenLinkResponseDataInner) HasTokenLinkId() bool`

HasTokenLinkId returns a boolean if a field has been set.

### GetTitle

`func (o *TokenLinkResponseDataInner) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *TokenLinkResponseDataInner) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *TokenLinkResponseDataInner) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *TokenLinkResponseDataInner) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetUrl

`func (o *TokenLinkResponseDataInner) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *TokenLinkResponseDataInner) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *TokenLinkResponseDataInner) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *TokenLinkResponseDataInner) HasUrl() bool`

HasUrl returns a boolean if a field has been set.

### GetExpireOn

`func (o *TokenLinkResponseDataInner) GetExpireOn() string`

GetExpireOn returns the ExpireOn field if non-nil, zero value otherwise.

### GetExpireOnOk

`func (o *TokenLinkResponseDataInner) GetExpireOnOk() (*string, bool)`

GetExpireOnOk returns a tuple with the ExpireOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireOn

`func (o *TokenLinkResponseDataInner) SetExpireOn(v string)`

SetExpireOn sets ExpireOn field to given value.

### HasExpireOn

`func (o *TokenLinkResponseDataInner) HasExpireOn() bool`

HasExpireOn returns a boolean if a field has been set.

### GetCreatedOn

`func (o *TokenLinkResponseDataInner) GetCreatedOn() string`

GetCreatedOn returns the CreatedOn field if non-nil, zero value otherwise.

### GetCreatedOnOk

`func (o *TokenLinkResponseDataInner) GetCreatedOnOk() (*string, bool)`

GetCreatedOnOk returns a tuple with the CreatedOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedOn

`func (o *TokenLinkResponseDataInner) SetCreatedOn(v string)`

SetCreatedOn sets CreatedOn field to given value.

### HasCreatedOn

`func (o *TokenLinkResponseDataInner) HasCreatedOn() bool`

HasCreatedOn returns a boolean if a field has been set.

### GetModifiedOn

`func (o *TokenLinkResponseDataInner) GetModifiedOn() string`

GetModifiedOn returns the ModifiedOn field if non-nil, zero value otherwise.

### GetModifiedOnOk

`func (o *TokenLinkResponseDataInner) GetModifiedOnOk() (*string, bool)`

GetModifiedOnOk returns a tuple with the ModifiedOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedOn

`func (o *TokenLinkResponseDataInner) SetModifiedOn(v string)`

SetModifiedOn sets ModifiedOn field to given value.

### HasModifiedOn

`func (o *TokenLinkResponseDataInner) HasModifiedOn() bool`

HasModifiedOn returns a boolean if a field has been set.

### GetCreatedBy

`func (o *TokenLinkResponseDataInner) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *TokenLinkResponseDataInner) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *TokenLinkResponseDataInner) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *TokenLinkResponseDataInner) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.

### GetModifiedBy

`func (o *TokenLinkResponseDataInner) GetModifiedBy() string`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *TokenLinkResponseDataInner) GetModifiedByOk() (*string, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *TokenLinkResponseDataInner) SetModifiedBy(v string)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *TokenLinkResponseDataInner) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.

### GetTokenLinkStatus

`func (o *TokenLinkResponseDataInner) GetTokenLinkStatus() string`

GetTokenLinkStatus returns the TokenLinkStatus field if non-nil, zero value otherwise.

### GetTokenLinkStatusOk

`func (o *TokenLinkResponseDataInner) GetTokenLinkStatusOk() (*string, bool)`

GetTokenLinkStatusOk returns a tuple with the TokenLinkStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokenLinkStatus

`func (o *TokenLinkResponseDataInner) SetTokenLinkStatus(v string)`

SetTokenLinkStatus sets TokenLinkStatus field to given value.

### HasTokenLinkStatus

`func (o *TokenLinkResponseDataInner) HasTokenLinkStatus() bool`

HasTokenLinkStatus returns a boolean if a field has been set.

### GetResponseType

`func (o *TokenLinkResponseDataInner) GetResponseType() string`

GetResponseType returns the ResponseType field if non-nil, zero value otherwise.

### GetResponseTypeOk

`func (o *TokenLinkResponseDataInner) GetResponseTypeOk() (*string, bool)`

GetResponseTypeOk returns a tuple with the ResponseType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseType

`func (o *TokenLinkResponseDataInner) SetResponseType(v string)`

SetResponseType sets ResponseType field to given value.

### HasResponseType

`func (o *TokenLinkResponseDataInner) HasResponseType() bool`

HasResponseType returns a boolean if a field has been set.

### GetCallBackParameters

`func (o *TokenLinkResponseDataInner) GetCallBackParameters() PaymentLinkResponseCallbackParameters`

GetCallBackParameters returns the CallBackParameters field if non-nil, zero value otherwise.

### GetCallBackParametersOk

`func (o *TokenLinkResponseDataInner) GetCallBackParametersOk() (*PaymentLinkResponseCallbackParameters, bool)`

GetCallBackParametersOk returns a tuple with the CallBackParameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallBackParameters

`func (o *TokenLinkResponseDataInner) SetCallBackParameters(v PaymentLinkResponseCallbackParameters)`

SetCallBackParameters sets CallBackParameters field to given value.

### HasCallBackParameters

`func (o *TokenLinkResponseDataInner) HasCallBackParameters() bool`

HasCallBackParameters returns a boolean if a field has been set.

### GetIntent

`func (o *TokenLinkResponseDataInner) GetIntent() SecureTokenLinkResponseIntent`

GetIntent returns the Intent field if non-nil, zero value otherwise.

### GetIntentOk

`func (o *TokenLinkResponseDataInner) GetIntentOk() (*SecureTokenLinkResponseIntent, bool)`

GetIntentOk returns a tuple with the Intent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntent

`func (o *TokenLinkResponseDataInner) SetIntent(v SecureTokenLinkResponseIntent)`

SetIntent sets Intent field to given value.

### HasIntent

`func (o *TokenLinkResponseDataInner) HasIntent() bool`

HasIntent returns a boolean if a field has been set.

### GetCustomers

`func (o *TokenLinkResponseDataInner) GetCustomers() []SecureTokenLinkResponseCustomersInner`

GetCustomers returns the Customers field if non-nil, zero value otherwise.

### GetCustomersOk

`func (o *TokenLinkResponseDataInner) GetCustomersOk() (*[]SecureTokenLinkResponseCustomersInner, bool)`

GetCustomersOk returns a tuple with the Customers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomers

`func (o *TokenLinkResponseDataInner) SetCustomers(v []SecureTokenLinkResponseCustomersInner)`

SetCustomers sets Customers field to given value.

### HasCustomers

`func (o *TokenLinkResponseDataInner) HasCustomers() bool`

HasCustomers returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



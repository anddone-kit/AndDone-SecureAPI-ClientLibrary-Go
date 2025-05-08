# SecureTokenLinkResponse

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

### NewSecureTokenLinkResponse

`func NewSecureTokenLinkResponse() *SecureTokenLinkResponse`

NewSecureTokenLinkResponse instantiates a new SecureTokenLinkResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecureTokenLinkResponseWithDefaults

`func NewSecureTokenLinkResponseWithDefaults() *SecureTokenLinkResponse`

NewSecureTokenLinkResponseWithDefaults instantiates a new SecureTokenLinkResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMerchantId

`func (o *SecureTokenLinkResponse) GetMerchantId() string`

GetMerchantId returns the MerchantId field if non-nil, zero value otherwise.

### GetMerchantIdOk

`func (o *SecureTokenLinkResponse) GetMerchantIdOk() (*string, bool)`

GetMerchantIdOk returns a tuple with the MerchantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMerchantId

`func (o *SecureTokenLinkResponse) SetMerchantId(v string)`

SetMerchantId sets MerchantId field to given value.

### HasMerchantId

`func (o *SecureTokenLinkResponse) HasMerchantId() bool`

HasMerchantId returns a boolean if a field has been set.

### GetTokenLinkId

`func (o *SecureTokenLinkResponse) GetTokenLinkId() string`

GetTokenLinkId returns the TokenLinkId field if non-nil, zero value otherwise.

### GetTokenLinkIdOk

`func (o *SecureTokenLinkResponse) GetTokenLinkIdOk() (*string, bool)`

GetTokenLinkIdOk returns a tuple with the TokenLinkId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokenLinkId

`func (o *SecureTokenLinkResponse) SetTokenLinkId(v string)`

SetTokenLinkId sets TokenLinkId field to given value.

### HasTokenLinkId

`func (o *SecureTokenLinkResponse) HasTokenLinkId() bool`

HasTokenLinkId returns a boolean if a field has been set.

### GetTitle

`func (o *SecureTokenLinkResponse) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *SecureTokenLinkResponse) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *SecureTokenLinkResponse) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *SecureTokenLinkResponse) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetUrl

`func (o *SecureTokenLinkResponse) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *SecureTokenLinkResponse) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *SecureTokenLinkResponse) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *SecureTokenLinkResponse) HasUrl() bool`

HasUrl returns a boolean if a field has been set.

### GetExpireOn

`func (o *SecureTokenLinkResponse) GetExpireOn() string`

GetExpireOn returns the ExpireOn field if non-nil, zero value otherwise.

### GetExpireOnOk

`func (o *SecureTokenLinkResponse) GetExpireOnOk() (*string, bool)`

GetExpireOnOk returns a tuple with the ExpireOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireOn

`func (o *SecureTokenLinkResponse) SetExpireOn(v string)`

SetExpireOn sets ExpireOn field to given value.

### HasExpireOn

`func (o *SecureTokenLinkResponse) HasExpireOn() bool`

HasExpireOn returns a boolean if a field has been set.

### GetCreatedOn

`func (o *SecureTokenLinkResponse) GetCreatedOn() string`

GetCreatedOn returns the CreatedOn field if non-nil, zero value otherwise.

### GetCreatedOnOk

`func (o *SecureTokenLinkResponse) GetCreatedOnOk() (*string, bool)`

GetCreatedOnOk returns a tuple with the CreatedOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedOn

`func (o *SecureTokenLinkResponse) SetCreatedOn(v string)`

SetCreatedOn sets CreatedOn field to given value.

### HasCreatedOn

`func (o *SecureTokenLinkResponse) HasCreatedOn() bool`

HasCreatedOn returns a boolean if a field has been set.

### GetModifiedOn

`func (o *SecureTokenLinkResponse) GetModifiedOn() string`

GetModifiedOn returns the ModifiedOn field if non-nil, zero value otherwise.

### GetModifiedOnOk

`func (o *SecureTokenLinkResponse) GetModifiedOnOk() (*string, bool)`

GetModifiedOnOk returns a tuple with the ModifiedOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedOn

`func (o *SecureTokenLinkResponse) SetModifiedOn(v string)`

SetModifiedOn sets ModifiedOn field to given value.

### HasModifiedOn

`func (o *SecureTokenLinkResponse) HasModifiedOn() bool`

HasModifiedOn returns a boolean if a field has been set.

### GetCreatedBy

`func (o *SecureTokenLinkResponse) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *SecureTokenLinkResponse) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *SecureTokenLinkResponse) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *SecureTokenLinkResponse) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.

### GetModifiedBy

`func (o *SecureTokenLinkResponse) GetModifiedBy() string`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *SecureTokenLinkResponse) GetModifiedByOk() (*string, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *SecureTokenLinkResponse) SetModifiedBy(v string)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *SecureTokenLinkResponse) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.

### GetTokenLinkStatus

`func (o *SecureTokenLinkResponse) GetTokenLinkStatus() string`

GetTokenLinkStatus returns the TokenLinkStatus field if non-nil, zero value otherwise.

### GetTokenLinkStatusOk

`func (o *SecureTokenLinkResponse) GetTokenLinkStatusOk() (*string, bool)`

GetTokenLinkStatusOk returns a tuple with the TokenLinkStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokenLinkStatus

`func (o *SecureTokenLinkResponse) SetTokenLinkStatus(v string)`

SetTokenLinkStatus sets TokenLinkStatus field to given value.

### HasTokenLinkStatus

`func (o *SecureTokenLinkResponse) HasTokenLinkStatus() bool`

HasTokenLinkStatus returns a boolean if a field has been set.

### GetResponseType

`func (o *SecureTokenLinkResponse) GetResponseType() string`

GetResponseType returns the ResponseType field if non-nil, zero value otherwise.

### GetResponseTypeOk

`func (o *SecureTokenLinkResponse) GetResponseTypeOk() (*string, bool)`

GetResponseTypeOk returns a tuple with the ResponseType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetResponseType

`func (o *SecureTokenLinkResponse) SetResponseType(v string)`

SetResponseType sets ResponseType field to given value.

### HasResponseType

`func (o *SecureTokenLinkResponse) HasResponseType() bool`

HasResponseType returns a boolean if a field has been set.

### GetCallBackParameters

`func (o *SecureTokenLinkResponse) GetCallBackParameters() PaymentLinkResponseCallbackParameters`

GetCallBackParameters returns the CallBackParameters field if non-nil, zero value otherwise.

### GetCallBackParametersOk

`func (o *SecureTokenLinkResponse) GetCallBackParametersOk() (*PaymentLinkResponseCallbackParameters, bool)`

GetCallBackParametersOk returns a tuple with the CallBackParameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallBackParameters

`func (o *SecureTokenLinkResponse) SetCallBackParameters(v PaymentLinkResponseCallbackParameters)`

SetCallBackParameters sets CallBackParameters field to given value.

### HasCallBackParameters

`func (o *SecureTokenLinkResponse) HasCallBackParameters() bool`

HasCallBackParameters returns a boolean if a field has been set.

### GetIntent

`func (o *SecureTokenLinkResponse) GetIntent() SecureTokenLinkResponseIntent`

GetIntent returns the Intent field if non-nil, zero value otherwise.

### GetIntentOk

`func (o *SecureTokenLinkResponse) GetIntentOk() (*SecureTokenLinkResponseIntent, bool)`

GetIntentOk returns a tuple with the Intent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntent

`func (o *SecureTokenLinkResponse) SetIntent(v SecureTokenLinkResponseIntent)`

SetIntent sets Intent field to given value.

### HasIntent

`func (o *SecureTokenLinkResponse) HasIntent() bool`

HasIntent returns a boolean if a field has been set.

### GetCustomers

`func (o *SecureTokenLinkResponse) GetCustomers() []SecureTokenLinkResponseCustomersInner`

GetCustomers returns the Customers field if non-nil, zero value otherwise.

### GetCustomersOk

`func (o *SecureTokenLinkResponse) GetCustomersOk() (*[]SecureTokenLinkResponseCustomersInner, bool)`

GetCustomersOk returns a tuple with the Customers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomers

`func (o *SecureTokenLinkResponse) SetCustomers(v []SecureTokenLinkResponseCustomersInner)`

SetCustomers sets Customers field to given value.

### HasCustomers

`func (o *SecureTokenLinkResponse) HasCustomers() bool`

HasCustomers returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



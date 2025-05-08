# SecureMerchantTokenShortResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**TokenLinkId** | Pointer to **string** |  | [optional] 
**MerchantId** | Pointer to **string** |  | [optional] 
**SelfToken** | Pointer to **string** |  | [optional] 
**TokenProvider** | Pointer to **string** |  | [optional] 
**AccountHolderName** | Pointer to **string** |  | [optional] 
**CardNumber** | Pointer to **string** |  | [optional] 
**CardExpiry** | Pointer to **string** |  | [optional] 
**RoutingNumber** | Pointer to **string** |  | [optional] 
**MaskedAccountNumber** | Pointer to **string** |  | [optional] 
**ProcessMethod** | Pointer to **string** |  | [optional] 
**ChannelType** | Pointer to **string** |  | [optional] 
**Address** | Pointer to [**TransactionPaymentResponseBillingContactAddress**](TransactionPaymentResponseBillingContactAddress.md) |  | [optional] 

## Methods

### NewSecureMerchantTokenShortResponse

`func NewSecureMerchantTokenShortResponse() *SecureMerchantTokenShortResponse`

NewSecureMerchantTokenShortResponse instantiates a new SecureMerchantTokenShortResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecureMerchantTokenShortResponseWithDefaults

`func NewSecureMerchantTokenShortResponseWithDefaults() *SecureMerchantTokenShortResponse`

NewSecureMerchantTokenShortResponseWithDefaults instantiates a new SecureMerchantTokenShortResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *SecureMerchantTokenShortResponse) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *SecureMerchantTokenShortResponse) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *SecureMerchantTokenShortResponse) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *SecureMerchantTokenShortResponse) HasId() bool`

HasId returns a boolean if a field has been set.

### GetTokenLinkId

`func (o *SecureMerchantTokenShortResponse) GetTokenLinkId() string`

GetTokenLinkId returns the TokenLinkId field if non-nil, zero value otherwise.

### GetTokenLinkIdOk

`func (o *SecureMerchantTokenShortResponse) GetTokenLinkIdOk() (*string, bool)`

GetTokenLinkIdOk returns a tuple with the TokenLinkId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokenLinkId

`func (o *SecureMerchantTokenShortResponse) SetTokenLinkId(v string)`

SetTokenLinkId sets TokenLinkId field to given value.

### HasTokenLinkId

`func (o *SecureMerchantTokenShortResponse) HasTokenLinkId() bool`

HasTokenLinkId returns a boolean if a field has been set.

### GetMerchantId

`func (o *SecureMerchantTokenShortResponse) GetMerchantId() string`

GetMerchantId returns the MerchantId field if non-nil, zero value otherwise.

### GetMerchantIdOk

`func (o *SecureMerchantTokenShortResponse) GetMerchantIdOk() (*string, bool)`

GetMerchantIdOk returns a tuple with the MerchantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMerchantId

`func (o *SecureMerchantTokenShortResponse) SetMerchantId(v string)`

SetMerchantId sets MerchantId field to given value.

### HasMerchantId

`func (o *SecureMerchantTokenShortResponse) HasMerchantId() bool`

HasMerchantId returns a boolean if a field has been set.

### GetSelfToken

`func (o *SecureMerchantTokenShortResponse) GetSelfToken() string`

GetSelfToken returns the SelfToken field if non-nil, zero value otherwise.

### GetSelfTokenOk

`func (o *SecureMerchantTokenShortResponse) GetSelfTokenOk() (*string, bool)`

GetSelfTokenOk returns a tuple with the SelfToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelfToken

`func (o *SecureMerchantTokenShortResponse) SetSelfToken(v string)`

SetSelfToken sets SelfToken field to given value.

### HasSelfToken

`func (o *SecureMerchantTokenShortResponse) HasSelfToken() bool`

HasSelfToken returns a boolean if a field has been set.

### GetTokenProvider

`func (o *SecureMerchantTokenShortResponse) GetTokenProvider() string`

GetTokenProvider returns the TokenProvider field if non-nil, zero value otherwise.

### GetTokenProviderOk

`func (o *SecureMerchantTokenShortResponse) GetTokenProviderOk() (*string, bool)`

GetTokenProviderOk returns a tuple with the TokenProvider field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTokenProvider

`func (o *SecureMerchantTokenShortResponse) SetTokenProvider(v string)`

SetTokenProvider sets TokenProvider field to given value.

### HasTokenProvider

`func (o *SecureMerchantTokenShortResponse) HasTokenProvider() bool`

HasTokenProvider returns a boolean if a field has been set.

### GetAccountHolderName

`func (o *SecureMerchantTokenShortResponse) GetAccountHolderName() string`

GetAccountHolderName returns the AccountHolderName field if non-nil, zero value otherwise.

### GetAccountHolderNameOk

`func (o *SecureMerchantTokenShortResponse) GetAccountHolderNameOk() (*string, bool)`

GetAccountHolderNameOk returns a tuple with the AccountHolderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountHolderName

`func (o *SecureMerchantTokenShortResponse) SetAccountHolderName(v string)`

SetAccountHolderName sets AccountHolderName field to given value.

### HasAccountHolderName

`func (o *SecureMerchantTokenShortResponse) HasAccountHolderName() bool`

HasAccountHolderName returns a boolean if a field has been set.

### GetCardNumber

`func (o *SecureMerchantTokenShortResponse) GetCardNumber() string`

GetCardNumber returns the CardNumber field if non-nil, zero value otherwise.

### GetCardNumberOk

`func (o *SecureMerchantTokenShortResponse) GetCardNumberOk() (*string, bool)`

GetCardNumberOk returns a tuple with the CardNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCardNumber

`func (o *SecureMerchantTokenShortResponse) SetCardNumber(v string)`

SetCardNumber sets CardNumber field to given value.

### HasCardNumber

`func (o *SecureMerchantTokenShortResponse) HasCardNumber() bool`

HasCardNumber returns a boolean if a field has been set.

### GetCardExpiry

`func (o *SecureMerchantTokenShortResponse) GetCardExpiry() string`

GetCardExpiry returns the CardExpiry field if non-nil, zero value otherwise.

### GetCardExpiryOk

`func (o *SecureMerchantTokenShortResponse) GetCardExpiryOk() (*string, bool)`

GetCardExpiryOk returns a tuple with the CardExpiry field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCardExpiry

`func (o *SecureMerchantTokenShortResponse) SetCardExpiry(v string)`

SetCardExpiry sets CardExpiry field to given value.

### HasCardExpiry

`func (o *SecureMerchantTokenShortResponse) HasCardExpiry() bool`

HasCardExpiry returns a boolean if a field has been set.

### GetRoutingNumber

`func (o *SecureMerchantTokenShortResponse) GetRoutingNumber() string`

GetRoutingNumber returns the RoutingNumber field if non-nil, zero value otherwise.

### GetRoutingNumberOk

`func (o *SecureMerchantTokenShortResponse) GetRoutingNumberOk() (*string, bool)`

GetRoutingNumberOk returns a tuple with the RoutingNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoutingNumber

`func (o *SecureMerchantTokenShortResponse) SetRoutingNumber(v string)`

SetRoutingNumber sets RoutingNumber field to given value.

### HasRoutingNumber

`func (o *SecureMerchantTokenShortResponse) HasRoutingNumber() bool`

HasRoutingNumber returns a boolean if a field has been set.

### GetMaskedAccountNumber

`func (o *SecureMerchantTokenShortResponse) GetMaskedAccountNumber() string`

GetMaskedAccountNumber returns the MaskedAccountNumber field if non-nil, zero value otherwise.

### GetMaskedAccountNumberOk

`func (o *SecureMerchantTokenShortResponse) GetMaskedAccountNumberOk() (*string, bool)`

GetMaskedAccountNumberOk returns a tuple with the MaskedAccountNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaskedAccountNumber

`func (o *SecureMerchantTokenShortResponse) SetMaskedAccountNumber(v string)`

SetMaskedAccountNumber sets MaskedAccountNumber field to given value.

### HasMaskedAccountNumber

`func (o *SecureMerchantTokenShortResponse) HasMaskedAccountNumber() bool`

HasMaskedAccountNumber returns a boolean if a field has been set.

### GetProcessMethod

`func (o *SecureMerchantTokenShortResponse) GetProcessMethod() string`

GetProcessMethod returns the ProcessMethod field if non-nil, zero value otherwise.

### GetProcessMethodOk

`func (o *SecureMerchantTokenShortResponse) GetProcessMethodOk() (*string, bool)`

GetProcessMethodOk returns a tuple with the ProcessMethod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessMethod

`func (o *SecureMerchantTokenShortResponse) SetProcessMethod(v string)`

SetProcessMethod sets ProcessMethod field to given value.

### HasProcessMethod

`func (o *SecureMerchantTokenShortResponse) HasProcessMethod() bool`

HasProcessMethod returns a boolean if a field has been set.

### GetChannelType

`func (o *SecureMerchantTokenShortResponse) GetChannelType() string`

GetChannelType returns the ChannelType field if non-nil, zero value otherwise.

### GetChannelTypeOk

`func (o *SecureMerchantTokenShortResponse) GetChannelTypeOk() (*string, bool)`

GetChannelTypeOk returns a tuple with the ChannelType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelType

`func (o *SecureMerchantTokenShortResponse) SetChannelType(v string)`

SetChannelType sets ChannelType field to given value.

### HasChannelType

`func (o *SecureMerchantTokenShortResponse) HasChannelType() bool`

HasChannelType returns a boolean if a field has been set.

### GetAddress

`func (o *SecureMerchantTokenShortResponse) GetAddress() TransactionPaymentResponseBillingContactAddress`

GetAddress returns the Address field if non-nil, zero value otherwise.

### GetAddressOk

`func (o *SecureMerchantTokenShortResponse) GetAddressOk() (*TransactionPaymentResponseBillingContactAddress, bool)`

GetAddressOk returns a tuple with the Address field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddress

`func (o *SecureMerchantTokenShortResponse) SetAddress(v TransactionPaymentResponseBillingContactAddress)`

SetAddress sets Address field to given value.

### HasAddress

`func (o *SecureMerchantTokenShortResponse) HasAddress() bool`

HasAddress returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



# PaymentResponseDto

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**PaymentId** | Pointer to **string** |  | [optional] 
**MerchantId** | Pointer to **string** |  | [optional] 
**VendorId** | Pointer to **string** |  | [optional] 
**PaymentStatus** | Pointer to **string** |  | [optional] 
**PaymentMethodStatus** | Pointer to **string** |  | [optional] 
**PaymentMethod** | Pointer to **string** |  | [optional] 
**Amount** | Pointer to **float32** |  | [optional] 
**Data** | Pointer to [**DataDto**](DataDto.md) |  | [optional] 
**BankAccountDetails** | Pointer to **string** | JSON-encoded string containing bank account details | [optional] 
**VendorAddress** | Pointer to **string** | JSON-encoded string containing vendor address | [optional] 

## Methods

### NewPaymentResponseDto

`func NewPaymentResponseDto() *PaymentResponseDto`

NewPaymentResponseDto instantiates a new PaymentResponseDto object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPaymentResponseDtoWithDefaults

`func NewPaymentResponseDtoWithDefaults() *PaymentResponseDto`

NewPaymentResponseDtoWithDefaults instantiates a new PaymentResponseDto object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *PaymentResponseDto) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *PaymentResponseDto) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *PaymentResponseDto) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *PaymentResponseDto) HasId() bool`

HasId returns a boolean if a field has been set.

### GetPaymentId

`func (o *PaymentResponseDto) GetPaymentId() string`

GetPaymentId returns the PaymentId field if non-nil, zero value otherwise.

### GetPaymentIdOk

`func (o *PaymentResponseDto) GetPaymentIdOk() (*string, bool)`

GetPaymentIdOk returns a tuple with the PaymentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentId

`func (o *PaymentResponseDto) SetPaymentId(v string)`

SetPaymentId sets PaymentId field to given value.

### HasPaymentId

`func (o *PaymentResponseDto) HasPaymentId() bool`

HasPaymentId returns a boolean if a field has been set.

### GetMerchantId

`func (o *PaymentResponseDto) GetMerchantId() string`

GetMerchantId returns the MerchantId field if non-nil, zero value otherwise.

### GetMerchantIdOk

`func (o *PaymentResponseDto) GetMerchantIdOk() (*string, bool)`

GetMerchantIdOk returns a tuple with the MerchantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMerchantId

`func (o *PaymentResponseDto) SetMerchantId(v string)`

SetMerchantId sets MerchantId field to given value.

### HasMerchantId

`func (o *PaymentResponseDto) HasMerchantId() bool`

HasMerchantId returns a boolean if a field has been set.

### GetVendorId

`func (o *PaymentResponseDto) GetVendorId() string`

GetVendorId returns the VendorId field if non-nil, zero value otherwise.

### GetVendorIdOk

`func (o *PaymentResponseDto) GetVendorIdOk() (*string, bool)`

GetVendorIdOk returns a tuple with the VendorId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendorId

`func (o *PaymentResponseDto) SetVendorId(v string)`

SetVendorId sets VendorId field to given value.

### HasVendorId

`func (o *PaymentResponseDto) HasVendorId() bool`

HasVendorId returns a boolean if a field has been set.

### GetPaymentStatus

`func (o *PaymentResponseDto) GetPaymentStatus() string`

GetPaymentStatus returns the PaymentStatus field if non-nil, zero value otherwise.

### GetPaymentStatusOk

`func (o *PaymentResponseDto) GetPaymentStatusOk() (*string, bool)`

GetPaymentStatusOk returns a tuple with the PaymentStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentStatus

`func (o *PaymentResponseDto) SetPaymentStatus(v string)`

SetPaymentStatus sets PaymentStatus field to given value.

### HasPaymentStatus

`func (o *PaymentResponseDto) HasPaymentStatus() bool`

HasPaymentStatus returns a boolean if a field has been set.

### GetPaymentMethodStatus

`func (o *PaymentResponseDto) GetPaymentMethodStatus() string`

GetPaymentMethodStatus returns the PaymentMethodStatus field if non-nil, zero value otherwise.

### GetPaymentMethodStatusOk

`func (o *PaymentResponseDto) GetPaymentMethodStatusOk() (*string, bool)`

GetPaymentMethodStatusOk returns a tuple with the PaymentMethodStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentMethodStatus

`func (o *PaymentResponseDto) SetPaymentMethodStatus(v string)`

SetPaymentMethodStatus sets PaymentMethodStatus field to given value.

### HasPaymentMethodStatus

`func (o *PaymentResponseDto) HasPaymentMethodStatus() bool`

HasPaymentMethodStatus returns a boolean if a field has been set.

### GetPaymentMethod

`func (o *PaymentResponseDto) GetPaymentMethod() string`

GetPaymentMethod returns the PaymentMethod field if non-nil, zero value otherwise.

### GetPaymentMethodOk

`func (o *PaymentResponseDto) GetPaymentMethodOk() (*string, bool)`

GetPaymentMethodOk returns a tuple with the PaymentMethod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentMethod

`func (o *PaymentResponseDto) SetPaymentMethod(v string)`

SetPaymentMethod sets PaymentMethod field to given value.

### HasPaymentMethod

`func (o *PaymentResponseDto) HasPaymentMethod() bool`

HasPaymentMethod returns a boolean if a field has been set.

### GetAmount

`func (o *PaymentResponseDto) GetAmount() float32`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *PaymentResponseDto) GetAmountOk() (*float32, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *PaymentResponseDto) SetAmount(v float32)`

SetAmount sets Amount field to given value.

### HasAmount

`func (o *PaymentResponseDto) HasAmount() bool`

HasAmount returns a boolean if a field has been set.

### GetData

`func (o *PaymentResponseDto) GetData() DataDto`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *PaymentResponseDto) GetDataOk() (*DataDto, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *PaymentResponseDto) SetData(v DataDto)`

SetData sets Data field to given value.

### HasData

`func (o *PaymentResponseDto) HasData() bool`

HasData returns a boolean if a field has been set.

### GetBankAccountDetails

`func (o *PaymentResponseDto) GetBankAccountDetails() string`

GetBankAccountDetails returns the BankAccountDetails field if non-nil, zero value otherwise.

### GetBankAccountDetailsOk

`func (o *PaymentResponseDto) GetBankAccountDetailsOk() (*string, bool)`

GetBankAccountDetailsOk returns a tuple with the BankAccountDetails field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBankAccountDetails

`func (o *PaymentResponseDto) SetBankAccountDetails(v string)`

SetBankAccountDetails sets BankAccountDetails field to given value.

### HasBankAccountDetails

`func (o *PaymentResponseDto) HasBankAccountDetails() bool`

HasBankAccountDetails returns a boolean if a field has been set.

### GetVendorAddress

`func (o *PaymentResponseDto) GetVendorAddress() string`

GetVendorAddress returns the VendorAddress field if non-nil, zero value otherwise.

### GetVendorAddressOk

`func (o *PaymentResponseDto) GetVendorAddressOk() (*string, bool)`

GetVendorAddressOk returns a tuple with the VendorAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendorAddress

`func (o *PaymentResponseDto) SetVendorAddress(v string)`

SetVendorAddress sets VendorAddress field to given value.

### HasVendorAddress

`func (o *PaymentResponseDto) HasVendorAddress() bool`

HasVendorAddress returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



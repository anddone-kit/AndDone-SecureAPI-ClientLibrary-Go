# PaymentDetailResponseDTO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MerchantId** | Pointer to **string** |  | [optional] 
**VendorId** | Pointer to **string** |  | [optional] 
**VendorName** | Pointer to **string** |  | [optional] 
**MerchantDBAName** | Pointer to **string** |  | [optional] 
**PaymentId** | Pointer to **string** |  | [optional] 
**CheckNumber** | Pointer to **float32** |  | [optional] 
**PaymentMethod** | Pointer to **string** |  | [optional] 
**Amount** | Pointer to **float32** |  | [optional] 
**BankName** | Pointer to **string** |  | [optional] 
**BankAccountNumber** | Pointer to **string** |  | [optional] 
**PaymentStatus** | Pointer to **string** |  | [optional] 
**PaymentMethodStatus** | Pointer to **string** |  | [optional] 
**RemittanceData** | Pointer to **string** |  | [optional] 

## Methods

### NewPaymentDetailResponseDTO

`func NewPaymentDetailResponseDTO() *PaymentDetailResponseDTO`

NewPaymentDetailResponseDTO instantiates a new PaymentDetailResponseDTO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPaymentDetailResponseDTOWithDefaults

`func NewPaymentDetailResponseDTOWithDefaults() *PaymentDetailResponseDTO`

NewPaymentDetailResponseDTOWithDefaults instantiates a new PaymentDetailResponseDTO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMerchantId

`func (o *PaymentDetailResponseDTO) GetMerchantId() string`

GetMerchantId returns the MerchantId field if non-nil, zero value otherwise.

### GetMerchantIdOk

`func (o *PaymentDetailResponseDTO) GetMerchantIdOk() (*string, bool)`

GetMerchantIdOk returns a tuple with the MerchantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMerchantId

`func (o *PaymentDetailResponseDTO) SetMerchantId(v string)`

SetMerchantId sets MerchantId field to given value.

### HasMerchantId

`func (o *PaymentDetailResponseDTO) HasMerchantId() bool`

HasMerchantId returns a boolean if a field has been set.

### GetVendorId

`func (o *PaymentDetailResponseDTO) GetVendorId() string`

GetVendorId returns the VendorId field if non-nil, zero value otherwise.

### GetVendorIdOk

`func (o *PaymentDetailResponseDTO) GetVendorIdOk() (*string, bool)`

GetVendorIdOk returns a tuple with the VendorId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendorId

`func (o *PaymentDetailResponseDTO) SetVendorId(v string)`

SetVendorId sets VendorId field to given value.

### HasVendorId

`func (o *PaymentDetailResponseDTO) HasVendorId() bool`

HasVendorId returns a boolean if a field has been set.

### GetVendorName

`func (o *PaymentDetailResponseDTO) GetVendorName() string`

GetVendorName returns the VendorName field if non-nil, zero value otherwise.

### GetVendorNameOk

`func (o *PaymentDetailResponseDTO) GetVendorNameOk() (*string, bool)`

GetVendorNameOk returns a tuple with the VendorName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendorName

`func (o *PaymentDetailResponseDTO) SetVendorName(v string)`

SetVendorName sets VendorName field to given value.

### HasVendorName

`func (o *PaymentDetailResponseDTO) HasVendorName() bool`

HasVendorName returns a boolean if a field has been set.

### GetMerchantDBAName

`func (o *PaymentDetailResponseDTO) GetMerchantDBAName() string`

GetMerchantDBAName returns the MerchantDBAName field if non-nil, zero value otherwise.

### GetMerchantDBANameOk

`func (o *PaymentDetailResponseDTO) GetMerchantDBANameOk() (*string, bool)`

GetMerchantDBANameOk returns a tuple with the MerchantDBAName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMerchantDBAName

`func (o *PaymentDetailResponseDTO) SetMerchantDBAName(v string)`

SetMerchantDBAName sets MerchantDBAName field to given value.

### HasMerchantDBAName

`func (o *PaymentDetailResponseDTO) HasMerchantDBAName() bool`

HasMerchantDBAName returns a boolean if a field has been set.

### GetPaymentId

`func (o *PaymentDetailResponseDTO) GetPaymentId() string`

GetPaymentId returns the PaymentId field if non-nil, zero value otherwise.

### GetPaymentIdOk

`func (o *PaymentDetailResponseDTO) GetPaymentIdOk() (*string, bool)`

GetPaymentIdOk returns a tuple with the PaymentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentId

`func (o *PaymentDetailResponseDTO) SetPaymentId(v string)`

SetPaymentId sets PaymentId field to given value.

### HasPaymentId

`func (o *PaymentDetailResponseDTO) HasPaymentId() bool`

HasPaymentId returns a boolean if a field has been set.

### GetCheckNumber

`func (o *PaymentDetailResponseDTO) GetCheckNumber() float32`

GetCheckNumber returns the CheckNumber field if non-nil, zero value otherwise.

### GetCheckNumberOk

`func (o *PaymentDetailResponseDTO) GetCheckNumberOk() (*float32, bool)`

GetCheckNumberOk returns a tuple with the CheckNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCheckNumber

`func (o *PaymentDetailResponseDTO) SetCheckNumber(v float32)`

SetCheckNumber sets CheckNumber field to given value.

### HasCheckNumber

`func (o *PaymentDetailResponseDTO) HasCheckNumber() bool`

HasCheckNumber returns a boolean if a field has been set.

### GetPaymentMethod

`func (o *PaymentDetailResponseDTO) GetPaymentMethod() string`

GetPaymentMethod returns the PaymentMethod field if non-nil, zero value otherwise.

### GetPaymentMethodOk

`func (o *PaymentDetailResponseDTO) GetPaymentMethodOk() (*string, bool)`

GetPaymentMethodOk returns a tuple with the PaymentMethod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentMethod

`func (o *PaymentDetailResponseDTO) SetPaymentMethod(v string)`

SetPaymentMethod sets PaymentMethod field to given value.

### HasPaymentMethod

`func (o *PaymentDetailResponseDTO) HasPaymentMethod() bool`

HasPaymentMethod returns a boolean if a field has been set.

### GetAmount

`func (o *PaymentDetailResponseDTO) GetAmount() float32`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *PaymentDetailResponseDTO) GetAmountOk() (*float32, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *PaymentDetailResponseDTO) SetAmount(v float32)`

SetAmount sets Amount field to given value.

### HasAmount

`func (o *PaymentDetailResponseDTO) HasAmount() bool`

HasAmount returns a boolean if a field has been set.

### GetBankName

`func (o *PaymentDetailResponseDTO) GetBankName() string`

GetBankName returns the BankName field if non-nil, zero value otherwise.

### GetBankNameOk

`func (o *PaymentDetailResponseDTO) GetBankNameOk() (*string, bool)`

GetBankNameOk returns a tuple with the BankName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBankName

`func (o *PaymentDetailResponseDTO) SetBankName(v string)`

SetBankName sets BankName field to given value.

### HasBankName

`func (o *PaymentDetailResponseDTO) HasBankName() bool`

HasBankName returns a boolean if a field has been set.

### GetBankAccountNumber

`func (o *PaymentDetailResponseDTO) GetBankAccountNumber() string`

GetBankAccountNumber returns the BankAccountNumber field if non-nil, zero value otherwise.

### GetBankAccountNumberOk

`func (o *PaymentDetailResponseDTO) GetBankAccountNumberOk() (*string, bool)`

GetBankAccountNumberOk returns a tuple with the BankAccountNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBankAccountNumber

`func (o *PaymentDetailResponseDTO) SetBankAccountNumber(v string)`

SetBankAccountNumber sets BankAccountNumber field to given value.

### HasBankAccountNumber

`func (o *PaymentDetailResponseDTO) HasBankAccountNumber() bool`

HasBankAccountNumber returns a boolean if a field has been set.

### GetPaymentStatus

`func (o *PaymentDetailResponseDTO) GetPaymentStatus() string`

GetPaymentStatus returns the PaymentStatus field if non-nil, zero value otherwise.

### GetPaymentStatusOk

`func (o *PaymentDetailResponseDTO) GetPaymentStatusOk() (*string, bool)`

GetPaymentStatusOk returns a tuple with the PaymentStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentStatus

`func (o *PaymentDetailResponseDTO) SetPaymentStatus(v string)`

SetPaymentStatus sets PaymentStatus field to given value.

### HasPaymentStatus

`func (o *PaymentDetailResponseDTO) HasPaymentStatus() bool`

HasPaymentStatus returns a boolean if a field has been set.

### GetPaymentMethodStatus

`func (o *PaymentDetailResponseDTO) GetPaymentMethodStatus() string`

GetPaymentMethodStatus returns the PaymentMethodStatus field if non-nil, zero value otherwise.

### GetPaymentMethodStatusOk

`func (o *PaymentDetailResponseDTO) GetPaymentMethodStatusOk() (*string, bool)`

GetPaymentMethodStatusOk returns a tuple with the PaymentMethodStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentMethodStatus

`func (o *PaymentDetailResponseDTO) SetPaymentMethodStatus(v string)`

SetPaymentMethodStatus sets PaymentMethodStatus field to given value.

### HasPaymentMethodStatus

`func (o *PaymentDetailResponseDTO) HasPaymentMethodStatus() bool`

HasPaymentMethodStatus returns a boolean if a field has been set.

### GetRemittanceData

`func (o *PaymentDetailResponseDTO) GetRemittanceData() string`

GetRemittanceData returns the RemittanceData field if non-nil, zero value otherwise.

### GetRemittanceDataOk

`func (o *PaymentDetailResponseDTO) GetRemittanceDataOk() (*string, bool)`

GetRemittanceDataOk returns a tuple with the RemittanceData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemittanceData

`func (o *PaymentDetailResponseDTO) SetRemittanceData(v string)`

SetRemittanceData sets RemittanceData field to given value.

### HasRemittanceData

`func (o *PaymentDetailResponseDTO) HasRemittanceData() bool`

HasRemittanceData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



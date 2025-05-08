# PaymentRequestDtoData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CheckNumber** | Pointer to **int32** |  | [optional] 
**Memo** | Pointer to **string** |  | [optional] 
**CheckDate** | Pointer to **string** |  | [optional] 
**RemittanceData** | Pointer to [**PaymentRequestDtoDataRemittanceData**](PaymentRequestDtoDataRemittanceData.md) |  | [optional] 

## Methods

### NewPaymentRequestDtoData

`func NewPaymentRequestDtoData() *PaymentRequestDtoData`

NewPaymentRequestDtoData instantiates a new PaymentRequestDtoData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPaymentRequestDtoDataWithDefaults

`func NewPaymentRequestDtoDataWithDefaults() *PaymentRequestDtoData`

NewPaymentRequestDtoDataWithDefaults instantiates a new PaymentRequestDtoData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCheckNumber

`func (o *PaymentRequestDtoData) GetCheckNumber() int32`

GetCheckNumber returns the CheckNumber field if non-nil, zero value otherwise.

### GetCheckNumberOk

`func (o *PaymentRequestDtoData) GetCheckNumberOk() (*int32, bool)`

GetCheckNumberOk returns a tuple with the CheckNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCheckNumber

`func (o *PaymentRequestDtoData) SetCheckNumber(v int32)`

SetCheckNumber sets CheckNumber field to given value.

### HasCheckNumber

`func (o *PaymentRequestDtoData) HasCheckNumber() bool`

HasCheckNumber returns a boolean if a field has been set.

### GetMemo

`func (o *PaymentRequestDtoData) GetMemo() string`

GetMemo returns the Memo field if non-nil, zero value otherwise.

### GetMemoOk

`func (o *PaymentRequestDtoData) GetMemoOk() (*string, bool)`

GetMemoOk returns a tuple with the Memo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMemo

`func (o *PaymentRequestDtoData) SetMemo(v string)`

SetMemo sets Memo field to given value.

### HasMemo

`func (o *PaymentRequestDtoData) HasMemo() bool`

HasMemo returns a boolean if a field has been set.

### GetCheckDate

`func (o *PaymentRequestDtoData) GetCheckDate() string`

GetCheckDate returns the CheckDate field if non-nil, zero value otherwise.

### GetCheckDateOk

`func (o *PaymentRequestDtoData) GetCheckDateOk() (*string, bool)`

GetCheckDateOk returns a tuple with the CheckDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCheckDate

`func (o *PaymentRequestDtoData) SetCheckDate(v string)`

SetCheckDate sets CheckDate field to given value.

### HasCheckDate

`func (o *PaymentRequestDtoData) HasCheckDate() bool`

HasCheckDate returns a boolean if a field has been set.

### GetRemittanceData

`func (o *PaymentRequestDtoData) GetRemittanceData() PaymentRequestDtoDataRemittanceData`

GetRemittanceData returns the RemittanceData field if non-nil, zero value otherwise.

### GetRemittanceDataOk

`func (o *PaymentRequestDtoData) GetRemittanceDataOk() (*PaymentRequestDtoDataRemittanceData, bool)`

GetRemittanceDataOk returns a tuple with the RemittanceData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemittanceData

`func (o *PaymentRequestDtoData) SetRemittanceData(v PaymentRequestDtoDataRemittanceData)`

SetRemittanceData sets RemittanceData field to given value.

### HasRemittanceData

`func (o *PaymentRequestDtoData) HasRemittanceData() bool`

HasRemittanceData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



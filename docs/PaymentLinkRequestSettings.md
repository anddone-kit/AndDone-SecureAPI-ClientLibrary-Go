# PaymentLinkRequestSettings

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SelectedCustomerFields** | Pointer to **string** |  | [optional] 
**AdditionalDetailsPreference** | Pointer to **string** |  | [optional] 
**DisplaySummary** | Pointer to **bool** |  | [optional] 
**AcceptCustomerInfo** | Pointer to **bool** |  | [optional] 
**RemoveHeader** | Pointer to **bool** |  | [optional] 
**AcceptCard** | Pointer to **bool** |  | [optional] 
**AcceptBankAccount** | Pointer to **bool** |  | [optional] 
**SaveCustomer** | Pointer to **bool** |  | [optional] 
**SaveCustomerAccount** | Pointer to **bool** |  | [optional] 
**Intent** | [**PaymentLinkRequestSettingsIntent**](PaymentLinkRequestSettingsIntent.md) |  | 

## Methods

### NewPaymentLinkRequestSettings

`func NewPaymentLinkRequestSettings(intent PaymentLinkRequestSettingsIntent, ) *PaymentLinkRequestSettings`

NewPaymentLinkRequestSettings instantiates a new PaymentLinkRequestSettings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPaymentLinkRequestSettingsWithDefaults

`func NewPaymentLinkRequestSettingsWithDefaults() *PaymentLinkRequestSettings`

NewPaymentLinkRequestSettingsWithDefaults instantiates a new PaymentLinkRequestSettings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSelectedCustomerFields

`func (o *PaymentLinkRequestSettings) GetSelectedCustomerFields() string`

GetSelectedCustomerFields returns the SelectedCustomerFields field if non-nil, zero value otherwise.

### GetSelectedCustomerFieldsOk

`func (o *PaymentLinkRequestSettings) GetSelectedCustomerFieldsOk() (*string, bool)`

GetSelectedCustomerFieldsOk returns a tuple with the SelectedCustomerFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectedCustomerFields

`func (o *PaymentLinkRequestSettings) SetSelectedCustomerFields(v string)`

SetSelectedCustomerFields sets SelectedCustomerFields field to given value.

### HasSelectedCustomerFields

`func (o *PaymentLinkRequestSettings) HasSelectedCustomerFields() bool`

HasSelectedCustomerFields returns a boolean if a field has been set.

### GetAdditionalDetailsPreference

`func (o *PaymentLinkRequestSettings) GetAdditionalDetailsPreference() string`

GetAdditionalDetailsPreference returns the AdditionalDetailsPreference field if non-nil, zero value otherwise.

### GetAdditionalDetailsPreferenceOk

`func (o *PaymentLinkRequestSettings) GetAdditionalDetailsPreferenceOk() (*string, bool)`

GetAdditionalDetailsPreferenceOk returns a tuple with the AdditionalDetailsPreference field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdditionalDetailsPreference

`func (o *PaymentLinkRequestSettings) SetAdditionalDetailsPreference(v string)`

SetAdditionalDetailsPreference sets AdditionalDetailsPreference field to given value.

### HasAdditionalDetailsPreference

`func (o *PaymentLinkRequestSettings) HasAdditionalDetailsPreference() bool`

HasAdditionalDetailsPreference returns a boolean if a field has been set.

### GetDisplaySummary

`func (o *PaymentLinkRequestSettings) GetDisplaySummary() bool`

GetDisplaySummary returns the DisplaySummary field if non-nil, zero value otherwise.

### GetDisplaySummaryOk

`func (o *PaymentLinkRequestSettings) GetDisplaySummaryOk() (*bool, bool)`

GetDisplaySummaryOk returns a tuple with the DisplaySummary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplaySummary

`func (o *PaymentLinkRequestSettings) SetDisplaySummary(v bool)`

SetDisplaySummary sets DisplaySummary field to given value.

### HasDisplaySummary

`func (o *PaymentLinkRequestSettings) HasDisplaySummary() bool`

HasDisplaySummary returns a boolean if a field has been set.

### GetAcceptCustomerInfo

`func (o *PaymentLinkRequestSettings) GetAcceptCustomerInfo() bool`

GetAcceptCustomerInfo returns the AcceptCustomerInfo field if non-nil, zero value otherwise.

### GetAcceptCustomerInfoOk

`func (o *PaymentLinkRequestSettings) GetAcceptCustomerInfoOk() (*bool, bool)`

GetAcceptCustomerInfoOk returns a tuple with the AcceptCustomerInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAcceptCustomerInfo

`func (o *PaymentLinkRequestSettings) SetAcceptCustomerInfo(v bool)`

SetAcceptCustomerInfo sets AcceptCustomerInfo field to given value.

### HasAcceptCustomerInfo

`func (o *PaymentLinkRequestSettings) HasAcceptCustomerInfo() bool`

HasAcceptCustomerInfo returns a boolean if a field has been set.

### GetRemoveHeader

`func (o *PaymentLinkRequestSettings) GetRemoveHeader() bool`

GetRemoveHeader returns the RemoveHeader field if non-nil, zero value otherwise.

### GetRemoveHeaderOk

`func (o *PaymentLinkRequestSettings) GetRemoveHeaderOk() (*bool, bool)`

GetRemoveHeaderOk returns a tuple with the RemoveHeader field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemoveHeader

`func (o *PaymentLinkRequestSettings) SetRemoveHeader(v bool)`

SetRemoveHeader sets RemoveHeader field to given value.

### HasRemoveHeader

`func (o *PaymentLinkRequestSettings) HasRemoveHeader() bool`

HasRemoveHeader returns a boolean if a field has been set.

### GetAcceptCard

`func (o *PaymentLinkRequestSettings) GetAcceptCard() bool`

GetAcceptCard returns the AcceptCard field if non-nil, zero value otherwise.

### GetAcceptCardOk

`func (o *PaymentLinkRequestSettings) GetAcceptCardOk() (*bool, bool)`

GetAcceptCardOk returns a tuple with the AcceptCard field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAcceptCard

`func (o *PaymentLinkRequestSettings) SetAcceptCard(v bool)`

SetAcceptCard sets AcceptCard field to given value.

### HasAcceptCard

`func (o *PaymentLinkRequestSettings) HasAcceptCard() bool`

HasAcceptCard returns a boolean if a field has been set.

### GetAcceptBankAccount

`func (o *PaymentLinkRequestSettings) GetAcceptBankAccount() bool`

GetAcceptBankAccount returns the AcceptBankAccount field if non-nil, zero value otherwise.

### GetAcceptBankAccountOk

`func (o *PaymentLinkRequestSettings) GetAcceptBankAccountOk() (*bool, bool)`

GetAcceptBankAccountOk returns a tuple with the AcceptBankAccount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAcceptBankAccount

`func (o *PaymentLinkRequestSettings) SetAcceptBankAccount(v bool)`

SetAcceptBankAccount sets AcceptBankAccount field to given value.

### HasAcceptBankAccount

`func (o *PaymentLinkRequestSettings) HasAcceptBankAccount() bool`

HasAcceptBankAccount returns a boolean if a field has been set.

### GetSaveCustomer

`func (o *PaymentLinkRequestSettings) GetSaveCustomer() bool`

GetSaveCustomer returns the SaveCustomer field if non-nil, zero value otherwise.

### GetSaveCustomerOk

`func (o *PaymentLinkRequestSettings) GetSaveCustomerOk() (*bool, bool)`

GetSaveCustomerOk returns a tuple with the SaveCustomer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSaveCustomer

`func (o *PaymentLinkRequestSettings) SetSaveCustomer(v bool)`

SetSaveCustomer sets SaveCustomer field to given value.

### HasSaveCustomer

`func (o *PaymentLinkRequestSettings) HasSaveCustomer() bool`

HasSaveCustomer returns a boolean if a field has been set.

### GetSaveCustomerAccount

`func (o *PaymentLinkRequestSettings) GetSaveCustomerAccount() bool`

GetSaveCustomerAccount returns the SaveCustomerAccount field if non-nil, zero value otherwise.

### GetSaveCustomerAccountOk

`func (o *PaymentLinkRequestSettings) GetSaveCustomerAccountOk() (*bool, bool)`

GetSaveCustomerAccountOk returns a tuple with the SaveCustomerAccount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSaveCustomerAccount

`func (o *PaymentLinkRequestSettings) SetSaveCustomerAccount(v bool)`

SetSaveCustomerAccount sets SaveCustomerAccount field to given value.

### HasSaveCustomerAccount

`func (o *PaymentLinkRequestSettings) HasSaveCustomerAccount() bool`

HasSaveCustomerAccount returns a boolean if a field has been set.

### GetIntent

`func (o *PaymentLinkRequestSettings) GetIntent() PaymentLinkRequestSettingsIntent`

GetIntent returns the Intent field if non-nil, zero value otherwise.

### GetIntentOk

`func (o *PaymentLinkRequestSettings) GetIntentOk() (*PaymentLinkRequestSettingsIntent, bool)`

GetIntentOk returns a tuple with the Intent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntent

`func (o *PaymentLinkRequestSettings) SetIntent(v PaymentLinkRequestSettingsIntent)`

SetIntent sets Intent field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



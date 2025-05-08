# PFLitePaymentLinkRequestSettings

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**SelectedCustomerFields** | **string** |  | 
**AdditionalDetailsPreference** | **string** |  | 
**DisplaySummary** | Pointer to **bool** |  | [optional] 
**AcceptCustomerInfo** | Pointer to **bool** |  | [optional] 
**RemoveHeader** | Pointer to **bool** |  | [optional] 
**AcceptCard** | Pointer to **bool** |  | [optional] 
**AcceptBankAccount** | Pointer to **bool** |  | [optional] 
**SaveCustomer** | Pointer to **bool** |  | [optional] 
**SaveCustomerAccount** | Pointer to **bool** |  | [optional] 
**Intent** | [**PaymentLinkRequestSettingsIntent**](PaymentLinkRequestSettingsIntent.md) |  | 

## Methods

### NewPFLitePaymentLinkRequestSettings

`func NewPFLitePaymentLinkRequestSettings(selectedCustomerFields string, additionalDetailsPreference string, intent PaymentLinkRequestSettingsIntent, ) *PFLitePaymentLinkRequestSettings`

NewPFLitePaymentLinkRequestSettings instantiates a new PFLitePaymentLinkRequestSettings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPFLitePaymentLinkRequestSettingsWithDefaults

`func NewPFLitePaymentLinkRequestSettingsWithDefaults() *PFLitePaymentLinkRequestSettings`

NewPFLitePaymentLinkRequestSettingsWithDefaults instantiates a new PFLitePaymentLinkRequestSettings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSelectedCustomerFields

`func (o *PFLitePaymentLinkRequestSettings) GetSelectedCustomerFields() string`

GetSelectedCustomerFields returns the SelectedCustomerFields field if non-nil, zero value otherwise.

### GetSelectedCustomerFieldsOk

`func (o *PFLitePaymentLinkRequestSettings) GetSelectedCustomerFieldsOk() (*string, bool)`

GetSelectedCustomerFieldsOk returns a tuple with the SelectedCustomerFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectedCustomerFields

`func (o *PFLitePaymentLinkRequestSettings) SetSelectedCustomerFields(v string)`

SetSelectedCustomerFields sets SelectedCustomerFields field to given value.


### GetAdditionalDetailsPreference

`func (o *PFLitePaymentLinkRequestSettings) GetAdditionalDetailsPreference() string`

GetAdditionalDetailsPreference returns the AdditionalDetailsPreference field if non-nil, zero value otherwise.

### GetAdditionalDetailsPreferenceOk

`func (o *PFLitePaymentLinkRequestSettings) GetAdditionalDetailsPreferenceOk() (*string, bool)`

GetAdditionalDetailsPreferenceOk returns a tuple with the AdditionalDetailsPreference field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdditionalDetailsPreference

`func (o *PFLitePaymentLinkRequestSettings) SetAdditionalDetailsPreference(v string)`

SetAdditionalDetailsPreference sets AdditionalDetailsPreference field to given value.


### GetDisplaySummary

`func (o *PFLitePaymentLinkRequestSettings) GetDisplaySummary() bool`

GetDisplaySummary returns the DisplaySummary field if non-nil, zero value otherwise.

### GetDisplaySummaryOk

`func (o *PFLitePaymentLinkRequestSettings) GetDisplaySummaryOk() (*bool, bool)`

GetDisplaySummaryOk returns a tuple with the DisplaySummary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplaySummary

`func (o *PFLitePaymentLinkRequestSettings) SetDisplaySummary(v bool)`

SetDisplaySummary sets DisplaySummary field to given value.

### HasDisplaySummary

`func (o *PFLitePaymentLinkRequestSettings) HasDisplaySummary() bool`

HasDisplaySummary returns a boolean if a field has been set.

### GetAcceptCustomerInfo

`func (o *PFLitePaymentLinkRequestSettings) GetAcceptCustomerInfo() bool`

GetAcceptCustomerInfo returns the AcceptCustomerInfo field if non-nil, zero value otherwise.

### GetAcceptCustomerInfoOk

`func (o *PFLitePaymentLinkRequestSettings) GetAcceptCustomerInfoOk() (*bool, bool)`

GetAcceptCustomerInfoOk returns a tuple with the AcceptCustomerInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAcceptCustomerInfo

`func (o *PFLitePaymentLinkRequestSettings) SetAcceptCustomerInfo(v bool)`

SetAcceptCustomerInfo sets AcceptCustomerInfo field to given value.

### HasAcceptCustomerInfo

`func (o *PFLitePaymentLinkRequestSettings) HasAcceptCustomerInfo() bool`

HasAcceptCustomerInfo returns a boolean if a field has been set.

### GetRemoveHeader

`func (o *PFLitePaymentLinkRequestSettings) GetRemoveHeader() bool`

GetRemoveHeader returns the RemoveHeader field if non-nil, zero value otherwise.

### GetRemoveHeaderOk

`func (o *PFLitePaymentLinkRequestSettings) GetRemoveHeaderOk() (*bool, bool)`

GetRemoveHeaderOk returns a tuple with the RemoveHeader field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemoveHeader

`func (o *PFLitePaymentLinkRequestSettings) SetRemoveHeader(v bool)`

SetRemoveHeader sets RemoveHeader field to given value.

### HasRemoveHeader

`func (o *PFLitePaymentLinkRequestSettings) HasRemoveHeader() bool`

HasRemoveHeader returns a boolean if a field has been set.

### GetAcceptCard

`func (o *PFLitePaymentLinkRequestSettings) GetAcceptCard() bool`

GetAcceptCard returns the AcceptCard field if non-nil, zero value otherwise.

### GetAcceptCardOk

`func (o *PFLitePaymentLinkRequestSettings) GetAcceptCardOk() (*bool, bool)`

GetAcceptCardOk returns a tuple with the AcceptCard field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAcceptCard

`func (o *PFLitePaymentLinkRequestSettings) SetAcceptCard(v bool)`

SetAcceptCard sets AcceptCard field to given value.

### HasAcceptCard

`func (o *PFLitePaymentLinkRequestSettings) HasAcceptCard() bool`

HasAcceptCard returns a boolean if a field has been set.

### GetAcceptBankAccount

`func (o *PFLitePaymentLinkRequestSettings) GetAcceptBankAccount() bool`

GetAcceptBankAccount returns the AcceptBankAccount field if non-nil, zero value otherwise.

### GetAcceptBankAccountOk

`func (o *PFLitePaymentLinkRequestSettings) GetAcceptBankAccountOk() (*bool, bool)`

GetAcceptBankAccountOk returns a tuple with the AcceptBankAccount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAcceptBankAccount

`func (o *PFLitePaymentLinkRequestSettings) SetAcceptBankAccount(v bool)`

SetAcceptBankAccount sets AcceptBankAccount field to given value.

### HasAcceptBankAccount

`func (o *PFLitePaymentLinkRequestSettings) HasAcceptBankAccount() bool`

HasAcceptBankAccount returns a boolean if a field has been set.

### GetSaveCustomer

`func (o *PFLitePaymentLinkRequestSettings) GetSaveCustomer() bool`

GetSaveCustomer returns the SaveCustomer field if non-nil, zero value otherwise.

### GetSaveCustomerOk

`func (o *PFLitePaymentLinkRequestSettings) GetSaveCustomerOk() (*bool, bool)`

GetSaveCustomerOk returns a tuple with the SaveCustomer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSaveCustomer

`func (o *PFLitePaymentLinkRequestSettings) SetSaveCustomer(v bool)`

SetSaveCustomer sets SaveCustomer field to given value.

### HasSaveCustomer

`func (o *PFLitePaymentLinkRequestSettings) HasSaveCustomer() bool`

HasSaveCustomer returns a boolean if a field has been set.

### GetSaveCustomerAccount

`func (o *PFLitePaymentLinkRequestSettings) GetSaveCustomerAccount() bool`

GetSaveCustomerAccount returns the SaveCustomerAccount field if non-nil, zero value otherwise.

### GetSaveCustomerAccountOk

`func (o *PFLitePaymentLinkRequestSettings) GetSaveCustomerAccountOk() (*bool, bool)`

GetSaveCustomerAccountOk returns a tuple with the SaveCustomerAccount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSaveCustomerAccount

`func (o *PFLitePaymentLinkRequestSettings) SetSaveCustomerAccount(v bool)`

SetSaveCustomerAccount sets SaveCustomerAccount field to given value.

### HasSaveCustomerAccount

`func (o *PFLitePaymentLinkRequestSettings) HasSaveCustomerAccount() bool`

HasSaveCustomerAccount returns a boolean if a field has been set.

### GetIntent

`func (o *PFLitePaymentLinkRequestSettings) GetIntent() PaymentLinkRequestSettingsIntent`

GetIntent returns the Intent field if non-nil, zero value otherwise.

### GetIntentOk

`func (o *PFLitePaymentLinkRequestSettings) GetIntentOk() (*PaymentLinkRequestSettingsIntent, bool)`

GetIntentOk returns a tuple with the Intent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntent

`func (o *PFLitePaymentLinkRequestSettings) SetIntent(v PaymentLinkRequestSettingsIntent)`

SetIntent sets Intent field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



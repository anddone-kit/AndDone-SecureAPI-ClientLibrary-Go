# SecureUpdatePaymentLinkRequestSettings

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
**Intent** | Pointer to [**SecureUpdatePaymentLinkRequestSettingsIntent**](SecureUpdatePaymentLinkRequestSettingsIntent.md) |  | [optional] 

## Methods

### NewSecureUpdatePaymentLinkRequestSettings

`func NewSecureUpdatePaymentLinkRequestSettings() *SecureUpdatePaymentLinkRequestSettings`

NewSecureUpdatePaymentLinkRequestSettings instantiates a new SecureUpdatePaymentLinkRequestSettings object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecureUpdatePaymentLinkRequestSettingsWithDefaults

`func NewSecureUpdatePaymentLinkRequestSettingsWithDefaults() *SecureUpdatePaymentLinkRequestSettings`

NewSecureUpdatePaymentLinkRequestSettingsWithDefaults instantiates a new SecureUpdatePaymentLinkRequestSettings object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetSelectedCustomerFields

`func (o *SecureUpdatePaymentLinkRequestSettings) GetSelectedCustomerFields() string`

GetSelectedCustomerFields returns the SelectedCustomerFields field if non-nil, zero value otherwise.

### GetSelectedCustomerFieldsOk

`func (o *SecureUpdatePaymentLinkRequestSettings) GetSelectedCustomerFieldsOk() (*string, bool)`

GetSelectedCustomerFieldsOk returns a tuple with the SelectedCustomerFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSelectedCustomerFields

`func (o *SecureUpdatePaymentLinkRequestSettings) SetSelectedCustomerFields(v string)`

SetSelectedCustomerFields sets SelectedCustomerFields field to given value.

### HasSelectedCustomerFields

`func (o *SecureUpdatePaymentLinkRequestSettings) HasSelectedCustomerFields() bool`

HasSelectedCustomerFields returns a boolean if a field has been set.

### GetAdditionalDetailsPreference

`func (o *SecureUpdatePaymentLinkRequestSettings) GetAdditionalDetailsPreference() string`

GetAdditionalDetailsPreference returns the AdditionalDetailsPreference field if non-nil, zero value otherwise.

### GetAdditionalDetailsPreferenceOk

`func (o *SecureUpdatePaymentLinkRequestSettings) GetAdditionalDetailsPreferenceOk() (*string, bool)`

GetAdditionalDetailsPreferenceOk returns a tuple with the AdditionalDetailsPreference field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdditionalDetailsPreference

`func (o *SecureUpdatePaymentLinkRequestSettings) SetAdditionalDetailsPreference(v string)`

SetAdditionalDetailsPreference sets AdditionalDetailsPreference field to given value.

### HasAdditionalDetailsPreference

`func (o *SecureUpdatePaymentLinkRequestSettings) HasAdditionalDetailsPreference() bool`

HasAdditionalDetailsPreference returns a boolean if a field has been set.

### GetDisplaySummary

`func (o *SecureUpdatePaymentLinkRequestSettings) GetDisplaySummary() bool`

GetDisplaySummary returns the DisplaySummary field if non-nil, zero value otherwise.

### GetDisplaySummaryOk

`func (o *SecureUpdatePaymentLinkRequestSettings) GetDisplaySummaryOk() (*bool, bool)`

GetDisplaySummaryOk returns a tuple with the DisplaySummary field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDisplaySummary

`func (o *SecureUpdatePaymentLinkRequestSettings) SetDisplaySummary(v bool)`

SetDisplaySummary sets DisplaySummary field to given value.

### HasDisplaySummary

`func (o *SecureUpdatePaymentLinkRequestSettings) HasDisplaySummary() bool`

HasDisplaySummary returns a boolean if a field has been set.

### GetAcceptCustomerInfo

`func (o *SecureUpdatePaymentLinkRequestSettings) GetAcceptCustomerInfo() bool`

GetAcceptCustomerInfo returns the AcceptCustomerInfo field if non-nil, zero value otherwise.

### GetAcceptCustomerInfoOk

`func (o *SecureUpdatePaymentLinkRequestSettings) GetAcceptCustomerInfoOk() (*bool, bool)`

GetAcceptCustomerInfoOk returns a tuple with the AcceptCustomerInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAcceptCustomerInfo

`func (o *SecureUpdatePaymentLinkRequestSettings) SetAcceptCustomerInfo(v bool)`

SetAcceptCustomerInfo sets AcceptCustomerInfo field to given value.

### HasAcceptCustomerInfo

`func (o *SecureUpdatePaymentLinkRequestSettings) HasAcceptCustomerInfo() bool`

HasAcceptCustomerInfo returns a boolean if a field has been set.

### GetRemoveHeader

`func (o *SecureUpdatePaymentLinkRequestSettings) GetRemoveHeader() bool`

GetRemoveHeader returns the RemoveHeader field if non-nil, zero value otherwise.

### GetRemoveHeaderOk

`func (o *SecureUpdatePaymentLinkRequestSettings) GetRemoveHeaderOk() (*bool, bool)`

GetRemoveHeaderOk returns a tuple with the RemoveHeader field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemoveHeader

`func (o *SecureUpdatePaymentLinkRequestSettings) SetRemoveHeader(v bool)`

SetRemoveHeader sets RemoveHeader field to given value.

### HasRemoveHeader

`func (o *SecureUpdatePaymentLinkRequestSettings) HasRemoveHeader() bool`

HasRemoveHeader returns a boolean if a field has been set.

### GetAcceptCard

`func (o *SecureUpdatePaymentLinkRequestSettings) GetAcceptCard() bool`

GetAcceptCard returns the AcceptCard field if non-nil, zero value otherwise.

### GetAcceptCardOk

`func (o *SecureUpdatePaymentLinkRequestSettings) GetAcceptCardOk() (*bool, bool)`

GetAcceptCardOk returns a tuple with the AcceptCard field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAcceptCard

`func (o *SecureUpdatePaymentLinkRequestSettings) SetAcceptCard(v bool)`

SetAcceptCard sets AcceptCard field to given value.

### HasAcceptCard

`func (o *SecureUpdatePaymentLinkRequestSettings) HasAcceptCard() bool`

HasAcceptCard returns a boolean if a field has been set.

### GetAcceptBankAccount

`func (o *SecureUpdatePaymentLinkRequestSettings) GetAcceptBankAccount() bool`

GetAcceptBankAccount returns the AcceptBankAccount field if non-nil, zero value otherwise.

### GetAcceptBankAccountOk

`func (o *SecureUpdatePaymentLinkRequestSettings) GetAcceptBankAccountOk() (*bool, bool)`

GetAcceptBankAccountOk returns a tuple with the AcceptBankAccount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAcceptBankAccount

`func (o *SecureUpdatePaymentLinkRequestSettings) SetAcceptBankAccount(v bool)`

SetAcceptBankAccount sets AcceptBankAccount field to given value.

### HasAcceptBankAccount

`func (o *SecureUpdatePaymentLinkRequestSettings) HasAcceptBankAccount() bool`

HasAcceptBankAccount returns a boolean if a field has been set.

### GetSaveCustomer

`func (o *SecureUpdatePaymentLinkRequestSettings) GetSaveCustomer() bool`

GetSaveCustomer returns the SaveCustomer field if non-nil, zero value otherwise.

### GetSaveCustomerOk

`func (o *SecureUpdatePaymentLinkRequestSettings) GetSaveCustomerOk() (*bool, bool)`

GetSaveCustomerOk returns a tuple with the SaveCustomer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSaveCustomer

`func (o *SecureUpdatePaymentLinkRequestSettings) SetSaveCustomer(v bool)`

SetSaveCustomer sets SaveCustomer field to given value.

### HasSaveCustomer

`func (o *SecureUpdatePaymentLinkRequestSettings) HasSaveCustomer() bool`

HasSaveCustomer returns a boolean if a field has been set.

### GetSaveCustomerAccount

`func (o *SecureUpdatePaymentLinkRequestSettings) GetSaveCustomerAccount() bool`

GetSaveCustomerAccount returns the SaveCustomerAccount field if non-nil, zero value otherwise.

### GetSaveCustomerAccountOk

`func (o *SecureUpdatePaymentLinkRequestSettings) GetSaveCustomerAccountOk() (*bool, bool)`

GetSaveCustomerAccountOk returns a tuple with the SaveCustomerAccount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSaveCustomerAccount

`func (o *SecureUpdatePaymentLinkRequestSettings) SetSaveCustomerAccount(v bool)`

SetSaveCustomerAccount sets SaveCustomerAccount field to given value.

### HasSaveCustomerAccount

`func (o *SecureUpdatePaymentLinkRequestSettings) HasSaveCustomerAccount() bool`

HasSaveCustomerAccount returns a boolean if a field has been set.

### GetIntent

`func (o *SecureUpdatePaymentLinkRequestSettings) GetIntent() SecureUpdatePaymentLinkRequestSettingsIntent`

GetIntent returns the Intent field if non-nil, zero value otherwise.

### GetIntentOk

`func (o *SecureUpdatePaymentLinkRequestSettings) GetIntentOk() (*SecureUpdatePaymentLinkRequestSettingsIntent, bool)`

GetIntentOk returns a tuple with the Intent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntent

`func (o *SecureUpdatePaymentLinkRequestSettings) SetIntent(v SecureUpdatePaymentLinkRequestSettingsIntent)`

SetIntent sets Intent field to given value.

### HasIntent

`func (o *SecureUpdatePaymentLinkRequestSettings) HasIntent() bool`

HasIntent returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



# PFLitePaymentLinkRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**QuoteKey** | **string** |  | 
**IsPayInFull** | Pointer to **bool** |  | [optional] 
**Title** | **string** |  | 
**PaymentDescription** | **string** |  | 
**ExpireIn** | **string** |  | 
**ExpireInUnit** | **string** |  | 
**ReferenceDataList** | [**[]PFLitePaymentLinkRequestReferenceDataListInner**](PFLitePaymentLinkRequestReferenceDataListInner.md) |  | 
**CallbackParameters** | Pointer to [**PFLitePaymentLinkRequestCallbackParameters**](PFLitePaymentLinkRequestCallbackParameters.md) |  | [optional] 
**Customers** | Pointer to [**[]PFLitePaymentLinkRequestCustomersInner**](PFLitePaymentLinkRequestCustomersInner.md) |  | [optional] 
**Settings** | [**PFLitePaymentLinkRequestSettings**](PFLitePaymentLinkRequestSettings.md) |  | 

## Methods

### NewPFLitePaymentLinkRequest

`func NewPFLitePaymentLinkRequest(quoteKey string, title string, paymentDescription string, expireIn string, expireInUnit string, referenceDataList []PFLitePaymentLinkRequestReferenceDataListInner, settings PFLitePaymentLinkRequestSettings, ) *PFLitePaymentLinkRequest`

NewPFLitePaymentLinkRequest instantiates a new PFLitePaymentLinkRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPFLitePaymentLinkRequestWithDefaults

`func NewPFLitePaymentLinkRequestWithDefaults() *PFLitePaymentLinkRequest`

NewPFLitePaymentLinkRequestWithDefaults instantiates a new PFLitePaymentLinkRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetQuoteKey

`func (o *PFLitePaymentLinkRequest) GetQuoteKey() string`

GetQuoteKey returns the QuoteKey field if non-nil, zero value otherwise.

### GetQuoteKeyOk

`func (o *PFLitePaymentLinkRequest) GetQuoteKeyOk() (*string, bool)`

GetQuoteKeyOk returns a tuple with the QuoteKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuoteKey

`func (o *PFLitePaymentLinkRequest) SetQuoteKey(v string)`

SetQuoteKey sets QuoteKey field to given value.


### GetIsPayInFull

`func (o *PFLitePaymentLinkRequest) GetIsPayInFull() bool`

GetIsPayInFull returns the IsPayInFull field if non-nil, zero value otherwise.

### GetIsPayInFullOk

`func (o *PFLitePaymentLinkRequest) GetIsPayInFullOk() (*bool, bool)`

GetIsPayInFullOk returns a tuple with the IsPayInFull field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPayInFull

`func (o *PFLitePaymentLinkRequest) SetIsPayInFull(v bool)`

SetIsPayInFull sets IsPayInFull field to given value.

### HasIsPayInFull

`func (o *PFLitePaymentLinkRequest) HasIsPayInFull() bool`

HasIsPayInFull returns a boolean if a field has been set.

### GetTitle

`func (o *PFLitePaymentLinkRequest) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *PFLitePaymentLinkRequest) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *PFLitePaymentLinkRequest) SetTitle(v string)`

SetTitle sets Title field to given value.


### GetPaymentDescription

`func (o *PFLitePaymentLinkRequest) GetPaymentDescription() string`

GetPaymentDescription returns the PaymentDescription field if non-nil, zero value otherwise.

### GetPaymentDescriptionOk

`func (o *PFLitePaymentLinkRequest) GetPaymentDescriptionOk() (*string, bool)`

GetPaymentDescriptionOk returns a tuple with the PaymentDescription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentDescription

`func (o *PFLitePaymentLinkRequest) SetPaymentDescription(v string)`

SetPaymentDescription sets PaymentDescription field to given value.


### GetExpireIn

`func (o *PFLitePaymentLinkRequest) GetExpireIn() string`

GetExpireIn returns the ExpireIn field if non-nil, zero value otherwise.

### GetExpireInOk

`func (o *PFLitePaymentLinkRequest) GetExpireInOk() (*string, bool)`

GetExpireInOk returns a tuple with the ExpireIn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireIn

`func (o *PFLitePaymentLinkRequest) SetExpireIn(v string)`

SetExpireIn sets ExpireIn field to given value.


### GetExpireInUnit

`func (o *PFLitePaymentLinkRequest) GetExpireInUnit() string`

GetExpireInUnit returns the ExpireInUnit field if non-nil, zero value otherwise.

### GetExpireInUnitOk

`func (o *PFLitePaymentLinkRequest) GetExpireInUnitOk() (*string, bool)`

GetExpireInUnitOk returns a tuple with the ExpireInUnit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireInUnit

`func (o *PFLitePaymentLinkRequest) SetExpireInUnit(v string)`

SetExpireInUnit sets ExpireInUnit field to given value.


### GetReferenceDataList

`func (o *PFLitePaymentLinkRequest) GetReferenceDataList() []PFLitePaymentLinkRequestReferenceDataListInner`

GetReferenceDataList returns the ReferenceDataList field if non-nil, zero value otherwise.

### GetReferenceDataListOk

`func (o *PFLitePaymentLinkRequest) GetReferenceDataListOk() (*[]PFLitePaymentLinkRequestReferenceDataListInner, bool)`

GetReferenceDataListOk returns a tuple with the ReferenceDataList field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferenceDataList

`func (o *PFLitePaymentLinkRequest) SetReferenceDataList(v []PFLitePaymentLinkRequestReferenceDataListInner)`

SetReferenceDataList sets ReferenceDataList field to given value.


### GetCallbackParameters

`func (o *PFLitePaymentLinkRequest) GetCallbackParameters() PFLitePaymentLinkRequestCallbackParameters`

GetCallbackParameters returns the CallbackParameters field if non-nil, zero value otherwise.

### GetCallbackParametersOk

`func (o *PFLitePaymentLinkRequest) GetCallbackParametersOk() (*PFLitePaymentLinkRequestCallbackParameters, bool)`

GetCallbackParametersOk returns a tuple with the CallbackParameters field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCallbackParameters

`func (o *PFLitePaymentLinkRequest) SetCallbackParameters(v PFLitePaymentLinkRequestCallbackParameters)`

SetCallbackParameters sets CallbackParameters field to given value.

### HasCallbackParameters

`func (o *PFLitePaymentLinkRequest) HasCallbackParameters() bool`

HasCallbackParameters returns a boolean if a field has been set.

### GetCustomers

`func (o *PFLitePaymentLinkRequest) GetCustomers() []PFLitePaymentLinkRequestCustomersInner`

GetCustomers returns the Customers field if non-nil, zero value otherwise.

### GetCustomersOk

`func (o *PFLitePaymentLinkRequest) GetCustomersOk() (*[]PFLitePaymentLinkRequestCustomersInner, bool)`

GetCustomersOk returns a tuple with the Customers field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomers

`func (o *PFLitePaymentLinkRequest) SetCustomers(v []PFLitePaymentLinkRequestCustomersInner)`

SetCustomers sets Customers field to given value.

### HasCustomers

`func (o *PFLitePaymentLinkRequest) HasCustomers() bool`

HasCustomers returns a boolean if a field has been set.

### GetSettings

`func (o *PFLitePaymentLinkRequest) GetSettings() PFLitePaymentLinkRequestSettings`

GetSettings returns the Settings field if non-nil, zero value otherwise.

### GetSettingsOk

`func (o *PFLitePaymentLinkRequest) GetSettingsOk() (*PFLitePaymentLinkRequestSettings, bool)`

GetSettingsOk returns a tuple with the Settings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSettings

`func (o *PFLitePaymentLinkRequest) SetSettings(v PFLitePaymentLinkRequestSettings)`

SetSettings sets Settings field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



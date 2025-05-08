# PFEndorsementResponseItemPaymentIntent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**PaymentToken** | Pointer to **string** |  | [optional] 
**Title** | Pointer to **string** |  | [optional] 
**Amount** | Pointer to **float32** |  | [optional] 
**InvoiceNumber** | Pointer to **string** |  | [optional] 
**ExpireOn** | Pointer to **string** |  | [optional] 
**ShortDescription** | Pointer to **string** |  | [optional] 
**PaymentDescription** | Pointer to **string** |  | [optional] 
**Intent** | Pointer to [**PFEndorsementResponseItemPaymentIntentIntent**](PFEndorsementResponseItemPaymentIntentIntent.md) |  | [optional] 

## Methods

### NewPFEndorsementResponseItemPaymentIntent

`func NewPFEndorsementResponseItemPaymentIntent() *PFEndorsementResponseItemPaymentIntent`

NewPFEndorsementResponseItemPaymentIntent instantiates a new PFEndorsementResponseItemPaymentIntent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPFEndorsementResponseItemPaymentIntentWithDefaults

`func NewPFEndorsementResponseItemPaymentIntentWithDefaults() *PFEndorsementResponseItemPaymentIntent`

NewPFEndorsementResponseItemPaymentIntentWithDefaults instantiates a new PFEndorsementResponseItemPaymentIntent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetPaymentToken

`func (o *PFEndorsementResponseItemPaymentIntent) GetPaymentToken() string`

GetPaymentToken returns the PaymentToken field if non-nil, zero value otherwise.

### GetPaymentTokenOk

`func (o *PFEndorsementResponseItemPaymentIntent) GetPaymentTokenOk() (*string, bool)`

GetPaymentTokenOk returns a tuple with the PaymentToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentToken

`func (o *PFEndorsementResponseItemPaymentIntent) SetPaymentToken(v string)`

SetPaymentToken sets PaymentToken field to given value.

### HasPaymentToken

`func (o *PFEndorsementResponseItemPaymentIntent) HasPaymentToken() bool`

HasPaymentToken returns a boolean if a field has been set.

### GetTitle

`func (o *PFEndorsementResponseItemPaymentIntent) GetTitle() string`

GetTitle returns the Title field if non-nil, zero value otherwise.

### GetTitleOk

`func (o *PFEndorsementResponseItemPaymentIntent) GetTitleOk() (*string, bool)`

GetTitleOk returns a tuple with the Title field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTitle

`func (o *PFEndorsementResponseItemPaymentIntent) SetTitle(v string)`

SetTitle sets Title field to given value.

### HasTitle

`func (o *PFEndorsementResponseItemPaymentIntent) HasTitle() bool`

HasTitle returns a boolean if a field has been set.

### GetAmount

`func (o *PFEndorsementResponseItemPaymentIntent) GetAmount() float32`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *PFEndorsementResponseItemPaymentIntent) GetAmountOk() (*float32, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *PFEndorsementResponseItemPaymentIntent) SetAmount(v float32)`

SetAmount sets Amount field to given value.

### HasAmount

`func (o *PFEndorsementResponseItemPaymentIntent) HasAmount() bool`

HasAmount returns a boolean if a field has been set.

### GetInvoiceNumber

`func (o *PFEndorsementResponseItemPaymentIntent) GetInvoiceNumber() string`

GetInvoiceNumber returns the InvoiceNumber field if non-nil, zero value otherwise.

### GetInvoiceNumberOk

`func (o *PFEndorsementResponseItemPaymentIntent) GetInvoiceNumberOk() (*string, bool)`

GetInvoiceNumberOk returns a tuple with the InvoiceNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvoiceNumber

`func (o *PFEndorsementResponseItemPaymentIntent) SetInvoiceNumber(v string)`

SetInvoiceNumber sets InvoiceNumber field to given value.

### HasInvoiceNumber

`func (o *PFEndorsementResponseItemPaymentIntent) HasInvoiceNumber() bool`

HasInvoiceNumber returns a boolean if a field has been set.

### GetExpireOn

`func (o *PFEndorsementResponseItemPaymentIntent) GetExpireOn() string`

GetExpireOn returns the ExpireOn field if non-nil, zero value otherwise.

### GetExpireOnOk

`func (o *PFEndorsementResponseItemPaymentIntent) GetExpireOnOk() (*string, bool)`

GetExpireOnOk returns a tuple with the ExpireOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetExpireOn

`func (o *PFEndorsementResponseItemPaymentIntent) SetExpireOn(v string)`

SetExpireOn sets ExpireOn field to given value.

### HasExpireOn

`func (o *PFEndorsementResponseItemPaymentIntent) HasExpireOn() bool`

HasExpireOn returns a boolean if a field has been set.

### GetShortDescription

`func (o *PFEndorsementResponseItemPaymentIntent) GetShortDescription() string`

GetShortDescription returns the ShortDescription field if non-nil, zero value otherwise.

### GetShortDescriptionOk

`func (o *PFEndorsementResponseItemPaymentIntent) GetShortDescriptionOk() (*string, bool)`

GetShortDescriptionOk returns a tuple with the ShortDescription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShortDescription

`func (o *PFEndorsementResponseItemPaymentIntent) SetShortDescription(v string)`

SetShortDescription sets ShortDescription field to given value.

### HasShortDescription

`func (o *PFEndorsementResponseItemPaymentIntent) HasShortDescription() bool`

HasShortDescription returns a boolean if a field has been set.

### GetPaymentDescription

`func (o *PFEndorsementResponseItemPaymentIntent) GetPaymentDescription() string`

GetPaymentDescription returns the PaymentDescription field if non-nil, zero value otherwise.

### GetPaymentDescriptionOk

`func (o *PFEndorsementResponseItemPaymentIntent) GetPaymentDescriptionOk() (*string, bool)`

GetPaymentDescriptionOk returns a tuple with the PaymentDescription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentDescription

`func (o *PFEndorsementResponseItemPaymentIntent) SetPaymentDescription(v string)`

SetPaymentDescription sets PaymentDescription field to given value.

### HasPaymentDescription

`func (o *PFEndorsementResponseItemPaymentIntent) HasPaymentDescription() bool`

HasPaymentDescription returns a boolean if a field has been set.

### GetIntent

`func (o *PFEndorsementResponseItemPaymentIntent) GetIntent() PFEndorsementResponseItemPaymentIntentIntent`

GetIntent returns the Intent field if non-nil, zero value otherwise.

### GetIntentOk

`func (o *PFEndorsementResponseItemPaymentIntent) GetIntentOk() (*PFEndorsementResponseItemPaymentIntentIntent, bool)`

GetIntentOk returns a tuple with the Intent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntent

`func (o *PFEndorsementResponseItemPaymentIntent) SetIntent(v PFEndorsementResponseItemPaymentIntentIntent)`

SetIntent sets Intent field to given value.

### HasIntent

`func (o *PFEndorsementResponseItemPaymentIntent) HasIntent() bool`

HasIntent returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



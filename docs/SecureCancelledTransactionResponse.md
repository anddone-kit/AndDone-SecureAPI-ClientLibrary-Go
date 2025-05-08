# SecureCancelledTransactionResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TransactionStatus** | Pointer to **string** |  | [optional] 
**Message** | Pointer to **string** |  | [optional] 
**IsCancelled** | Pointer to **bool** |  | [optional] 
**TransactionId** | Pointer to **string** |  | [optional] 

## Methods

### NewSecureCancelledTransactionResponse

`func NewSecureCancelledTransactionResponse() *SecureCancelledTransactionResponse`

NewSecureCancelledTransactionResponse instantiates a new SecureCancelledTransactionResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecureCancelledTransactionResponseWithDefaults

`func NewSecureCancelledTransactionResponseWithDefaults() *SecureCancelledTransactionResponse`

NewSecureCancelledTransactionResponseWithDefaults instantiates a new SecureCancelledTransactionResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTransactionStatus

`func (o *SecureCancelledTransactionResponse) GetTransactionStatus() string`

GetTransactionStatus returns the TransactionStatus field if non-nil, zero value otherwise.

### GetTransactionStatusOk

`func (o *SecureCancelledTransactionResponse) GetTransactionStatusOk() (*string, bool)`

GetTransactionStatusOk returns a tuple with the TransactionStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionStatus

`func (o *SecureCancelledTransactionResponse) SetTransactionStatus(v string)`

SetTransactionStatus sets TransactionStatus field to given value.

### HasTransactionStatus

`func (o *SecureCancelledTransactionResponse) HasTransactionStatus() bool`

HasTransactionStatus returns a boolean if a field has been set.

### GetMessage

`func (o *SecureCancelledTransactionResponse) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *SecureCancelledTransactionResponse) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *SecureCancelledTransactionResponse) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *SecureCancelledTransactionResponse) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetIsCancelled

`func (o *SecureCancelledTransactionResponse) GetIsCancelled() bool`

GetIsCancelled returns the IsCancelled field if non-nil, zero value otherwise.

### GetIsCancelledOk

`func (o *SecureCancelledTransactionResponse) GetIsCancelledOk() (*bool, bool)`

GetIsCancelledOk returns a tuple with the IsCancelled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsCancelled

`func (o *SecureCancelledTransactionResponse) SetIsCancelled(v bool)`

SetIsCancelled sets IsCancelled field to given value.

### HasIsCancelled

`func (o *SecureCancelledTransactionResponse) HasIsCancelled() bool`

HasIsCancelled returns a boolean if a field has been set.

### GetTransactionId

`func (o *SecureCancelledTransactionResponse) GetTransactionId() string`

GetTransactionId returns the TransactionId field if non-nil, zero value otherwise.

### GetTransactionIdOk

`func (o *SecureCancelledTransactionResponse) GetTransactionIdOk() (*string, bool)`

GetTransactionIdOk returns a tuple with the TransactionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionId

`func (o *SecureCancelledTransactionResponse) SetTransactionId(v string)`

SetTransactionId sets TransactionId field to given value.

### HasTransactionId

`func (o *SecureCancelledTransactionResponse) HasTransactionId() bool`

HasTransactionId returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



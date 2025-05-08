# SecureTransactionCancelRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TransactionId** | **string** |  | 
**VoidReason** | **string** |  | 

## Methods

### NewSecureTransactionCancelRequest

`func NewSecureTransactionCancelRequest(transactionId string, voidReason string, ) *SecureTransactionCancelRequest`

NewSecureTransactionCancelRequest instantiates a new SecureTransactionCancelRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecureTransactionCancelRequestWithDefaults

`func NewSecureTransactionCancelRequestWithDefaults() *SecureTransactionCancelRequest`

NewSecureTransactionCancelRequestWithDefaults instantiates a new SecureTransactionCancelRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTransactionId

`func (o *SecureTransactionCancelRequest) GetTransactionId() string`

GetTransactionId returns the TransactionId field if non-nil, zero value otherwise.

### GetTransactionIdOk

`func (o *SecureTransactionCancelRequest) GetTransactionIdOk() (*string, bool)`

GetTransactionIdOk returns a tuple with the TransactionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionId

`func (o *SecureTransactionCancelRequest) SetTransactionId(v string)`

SetTransactionId sets TransactionId field to given value.


### GetVoidReason

`func (o *SecureTransactionCancelRequest) GetVoidReason() string`

GetVoidReason returns the VoidReason field if non-nil, zero value otherwise.

### GetVoidReasonOk

`func (o *SecureTransactionCancelRequest) GetVoidReasonOk() (*string, bool)`

GetVoidReasonOk returns a tuple with the VoidReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVoidReason

`func (o *SecureTransactionCancelRequest) SetVoidReason(v string)`

SetVoidReason sets VoidReason field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



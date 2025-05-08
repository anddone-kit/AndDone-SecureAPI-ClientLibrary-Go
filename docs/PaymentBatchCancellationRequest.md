# PaymentBatchCancellationRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MerchantId** | **string** |  | 
**BatchId** | **string** |  | 
**VoidReason** | **string** |  | 
**TransactionIds** | **[]string** |  | 

## Methods

### NewPaymentBatchCancellationRequest

`func NewPaymentBatchCancellationRequest(merchantId string, batchId string, voidReason string, transactionIds []string, ) *PaymentBatchCancellationRequest`

NewPaymentBatchCancellationRequest instantiates a new PaymentBatchCancellationRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPaymentBatchCancellationRequestWithDefaults

`func NewPaymentBatchCancellationRequestWithDefaults() *PaymentBatchCancellationRequest`

NewPaymentBatchCancellationRequestWithDefaults instantiates a new PaymentBatchCancellationRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMerchantId

`func (o *PaymentBatchCancellationRequest) GetMerchantId() string`

GetMerchantId returns the MerchantId field if non-nil, zero value otherwise.

### GetMerchantIdOk

`func (o *PaymentBatchCancellationRequest) GetMerchantIdOk() (*string, bool)`

GetMerchantIdOk returns a tuple with the MerchantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMerchantId

`func (o *PaymentBatchCancellationRequest) SetMerchantId(v string)`

SetMerchantId sets MerchantId field to given value.


### GetBatchId

`func (o *PaymentBatchCancellationRequest) GetBatchId() string`

GetBatchId returns the BatchId field if non-nil, zero value otherwise.

### GetBatchIdOk

`func (o *PaymentBatchCancellationRequest) GetBatchIdOk() (*string, bool)`

GetBatchIdOk returns a tuple with the BatchId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatchId

`func (o *PaymentBatchCancellationRequest) SetBatchId(v string)`

SetBatchId sets BatchId field to given value.


### GetVoidReason

`func (o *PaymentBatchCancellationRequest) GetVoidReason() string`

GetVoidReason returns the VoidReason field if non-nil, zero value otherwise.

### GetVoidReasonOk

`func (o *PaymentBatchCancellationRequest) GetVoidReasonOk() (*string, bool)`

GetVoidReasonOk returns a tuple with the VoidReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVoidReason

`func (o *PaymentBatchCancellationRequest) SetVoidReason(v string)`

SetVoidReason sets VoidReason field to given value.


### GetTransactionIds

`func (o *PaymentBatchCancellationRequest) GetTransactionIds() []string`

GetTransactionIds returns the TransactionIds field if non-nil, zero value otherwise.

### GetTransactionIdsOk

`func (o *PaymentBatchCancellationRequest) GetTransactionIdsOk() (*[]string, bool)`

GetTransactionIdsOk returns a tuple with the TransactionIds field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionIds

`func (o *PaymentBatchCancellationRequest) SetTransactionIds(v []string)`

SetTransactionIds sets TransactionIds field to given value.



[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



# PaymentBatchResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TotalRowCount** | Pointer to **float32** |  | [optional] 
**Data** | Pointer to [**[]PaymentBatchResponseDataInner**](PaymentBatchResponseDataInner.md) |  | [optional] 

## Methods

### NewPaymentBatchResponse

`func NewPaymentBatchResponse() *PaymentBatchResponse`

NewPaymentBatchResponse instantiates a new PaymentBatchResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPaymentBatchResponseWithDefaults

`func NewPaymentBatchResponseWithDefaults() *PaymentBatchResponse`

NewPaymentBatchResponseWithDefaults instantiates a new PaymentBatchResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTotalRowCount

`func (o *PaymentBatchResponse) GetTotalRowCount() float32`

GetTotalRowCount returns the TotalRowCount field if non-nil, zero value otherwise.

### GetTotalRowCountOk

`func (o *PaymentBatchResponse) GetTotalRowCountOk() (*float32, bool)`

GetTotalRowCountOk returns a tuple with the TotalRowCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalRowCount

`func (o *PaymentBatchResponse) SetTotalRowCount(v float32)`

SetTotalRowCount sets TotalRowCount field to given value.

### HasTotalRowCount

`func (o *PaymentBatchResponse) HasTotalRowCount() bool`

HasTotalRowCount returns a boolean if a field has been set.

### GetData

`func (o *PaymentBatchResponse) GetData() []PaymentBatchResponseDataInner`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *PaymentBatchResponse) GetDataOk() (*[]PaymentBatchResponseDataInner, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *PaymentBatchResponse) SetData(v []PaymentBatchResponseDataInner)`

SetData sets Data field to given value.

### HasData

`func (o *PaymentBatchResponse) HasData() bool`

HasData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



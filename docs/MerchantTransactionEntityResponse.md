# MerchantTransactionEntityResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TotalRowCount** | Pointer to **float32** |  | [optional] 
**Data** | Pointer to [**[]MerchantTransactionEntityResponseDataInner**](MerchantTransactionEntityResponseDataInner.md) |  | [optional] 

## Methods

### NewMerchantTransactionEntityResponse

`func NewMerchantTransactionEntityResponse() *MerchantTransactionEntityResponse`

NewMerchantTransactionEntityResponse instantiates a new MerchantTransactionEntityResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMerchantTransactionEntityResponseWithDefaults

`func NewMerchantTransactionEntityResponseWithDefaults() *MerchantTransactionEntityResponse`

NewMerchantTransactionEntityResponseWithDefaults instantiates a new MerchantTransactionEntityResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTotalRowCount

`func (o *MerchantTransactionEntityResponse) GetTotalRowCount() float32`

GetTotalRowCount returns the TotalRowCount field if non-nil, zero value otherwise.

### GetTotalRowCountOk

`func (o *MerchantTransactionEntityResponse) GetTotalRowCountOk() (*float32, bool)`

GetTotalRowCountOk returns a tuple with the TotalRowCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalRowCount

`func (o *MerchantTransactionEntityResponse) SetTotalRowCount(v float32)`

SetTotalRowCount sets TotalRowCount field to given value.

### HasTotalRowCount

`func (o *MerchantTransactionEntityResponse) HasTotalRowCount() bool`

HasTotalRowCount returns a boolean if a field has been set.

### GetData

`func (o *MerchantTransactionEntityResponse) GetData() []MerchantTransactionEntityResponseDataInner`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *MerchantTransactionEntityResponse) GetDataOk() (*[]MerchantTransactionEntityResponseDataInner, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *MerchantTransactionEntityResponse) SetData(v []MerchantTransactionEntityResponseDataInner)`

SetData sets Data field to given value.

### HasData

`func (o *MerchantTransactionEntityResponse) HasData() bool`

HasData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



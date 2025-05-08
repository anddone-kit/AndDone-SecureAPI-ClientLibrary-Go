# TokenLinkResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TotalRowCount** | Pointer to **float32** |  | [optional] 
**Data** | Pointer to [**[]TokenLinkResponseDataInner**](TokenLinkResponseDataInner.md) |  | [optional] 

## Methods

### NewTokenLinkResponse

`func NewTokenLinkResponse() *TokenLinkResponse`

NewTokenLinkResponse instantiates a new TokenLinkResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTokenLinkResponseWithDefaults

`func NewTokenLinkResponseWithDefaults() *TokenLinkResponse`

NewTokenLinkResponseWithDefaults instantiates a new TokenLinkResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTotalRowCount

`func (o *TokenLinkResponse) GetTotalRowCount() float32`

GetTotalRowCount returns the TotalRowCount field if non-nil, zero value otherwise.

### GetTotalRowCountOk

`func (o *TokenLinkResponse) GetTotalRowCountOk() (*float32, bool)`

GetTotalRowCountOk returns a tuple with the TotalRowCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalRowCount

`func (o *TokenLinkResponse) SetTotalRowCount(v float32)`

SetTotalRowCount sets TotalRowCount field to given value.

### HasTotalRowCount

`func (o *TokenLinkResponse) HasTotalRowCount() bool`

HasTotalRowCount returns a boolean if a field has been set.

### GetData

`func (o *TokenLinkResponse) GetData() []TokenLinkResponseDataInner`

GetData returns the Data field if non-nil, zero value otherwise.

### GetDataOk

`func (o *TokenLinkResponse) GetDataOk() (*[]TokenLinkResponseDataInner, bool)`

GetDataOk returns a tuple with the Data field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetData

`func (o *TokenLinkResponse) SetData(v []TokenLinkResponseDataInner)`

SetData sets Data field to given value.

### HasData

`func (o *TokenLinkResponse) HasData() bool`

HasData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



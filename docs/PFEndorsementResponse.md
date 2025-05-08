# PFEndorsementResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**IntegrationID** | Pointer to **string** |  | [optional] 
**IsSuccess** | Pointer to **bool** |  | [optional] 
**Message** | Pointer to **string** |  | [optional] 
**Item** | Pointer to [**PFEndorsementResponseItem**](PFEndorsementResponseItem.md) |  | [optional] 

## Methods

### NewPFEndorsementResponse

`func NewPFEndorsementResponse() *PFEndorsementResponse`

NewPFEndorsementResponse instantiates a new PFEndorsementResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPFEndorsementResponseWithDefaults

`func NewPFEndorsementResponseWithDefaults() *PFEndorsementResponse`

NewPFEndorsementResponseWithDefaults instantiates a new PFEndorsementResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetIntegrationID

`func (o *PFEndorsementResponse) GetIntegrationID() string`

GetIntegrationID returns the IntegrationID field if non-nil, zero value otherwise.

### GetIntegrationIDOk

`func (o *PFEndorsementResponse) GetIntegrationIDOk() (*string, bool)`

GetIntegrationIDOk returns a tuple with the IntegrationID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIntegrationID

`func (o *PFEndorsementResponse) SetIntegrationID(v string)`

SetIntegrationID sets IntegrationID field to given value.

### HasIntegrationID

`func (o *PFEndorsementResponse) HasIntegrationID() bool`

HasIntegrationID returns a boolean if a field has been set.

### GetIsSuccess

`func (o *PFEndorsementResponse) GetIsSuccess() bool`

GetIsSuccess returns the IsSuccess field if non-nil, zero value otherwise.

### GetIsSuccessOk

`func (o *PFEndorsementResponse) GetIsSuccessOk() (*bool, bool)`

GetIsSuccessOk returns a tuple with the IsSuccess field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsSuccess

`func (o *PFEndorsementResponse) SetIsSuccess(v bool)`

SetIsSuccess sets IsSuccess field to given value.

### HasIsSuccess

`func (o *PFEndorsementResponse) HasIsSuccess() bool`

HasIsSuccess returns a boolean if a field has been set.

### GetMessage

`func (o *PFEndorsementResponse) GetMessage() string`

GetMessage returns the Message field if non-nil, zero value otherwise.

### GetMessageOk

`func (o *PFEndorsementResponse) GetMessageOk() (*string, bool)`

GetMessageOk returns a tuple with the Message field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMessage

`func (o *PFEndorsementResponse) SetMessage(v string)`

SetMessage sets Message field to given value.

### HasMessage

`func (o *PFEndorsementResponse) HasMessage() bool`

HasMessage returns a boolean if a field has been set.

### GetItem

`func (o *PFEndorsementResponse) GetItem() PFEndorsementResponseItem`

GetItem returns the Item field if non-nil, zero value otherwise.

### GetItemOk

`func (o *PFEndorsementResponse) GetItemOk() (*PFEndorsementResponseItem, bool)`

GetItemOk returns a tuple with the Item field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetItem

`func (o *PFEndorsementResponse) SetItem(v PFEndorsementResponseItem)`

SetItem sets Item field to given value.

### HasItem

`func (o *PFEndorsementResponse) HasItem() bool`

HasItem returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



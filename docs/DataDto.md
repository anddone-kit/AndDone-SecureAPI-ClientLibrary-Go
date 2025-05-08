# DataDto

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**CheckNumber** | Pointer to **int32** |  | [optional] 
**Memo** | Pointer to **string** |  | [optional] 
**CheckDate** | Pointer to **string** |  | [optional] 
**RemittanceData** | Pointer to [**RemittanceDataDto**](RemittanceDataDto.md) |  | [optional] 

## Methods

### NewDataDto

`func NewDataDto() *DataDto`

NewDataDto instantiates a new DataDto object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewDataDtoWithDefaults

`func NewDataDtoWithDefaults() *DataDto`

NewDataDtoWithDefaults instantiates a new DataDto object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCheckNumber

`func (o *DataDto) GetCheckNumber() int32`

GetCheckNumber returns the CheckNumber field if non-nil, zero value otherwise.

### GetCheckNumberOk

`func (o *DataDto) GetCheckNumberOk() (*int32, bool)`

GetCheckNumberOk returns a tuple with the CheckNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCheckNumber

`func (o *DataDto) SetCheckNumber(v int32)`

SetCheckNumber sets CheckNumber field to given value.

### HasCheckNumber

`func (o *DataDto) HasCheckNumber() bool`

HasCheckNumber returns a boolean if a field has been set.

### GetMemo

`func (o *DataDto) GetMemo() string`

GetMemo returns the Memo field if non-nil, zero value otherwise.

### GetMemoOk

`func (o *DataDto) GetMemoOk() (*string, bool)`

GetMemoOk returns a tuple with the Memo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMemo

`func (o *DataDto) SetMemo(v string)`

SetMemo sets Memo field to given value.

### HasMemo

`func (o *DataDto) HasMemo() bool`

HasMemo returns a boolean if a field has been set.

### GetCheckDate

`func (o *DataDto) GetCheckDate() string`

GetCheckDate returns the CheckDate field if non-nil, zero value otherwise.

### GetCheckDateOk

`func (o *DataDto) GetCheckDateOk() (*string, bool)`

GetCheckDateOk returns a tuple with the CheckDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCheckDate

`func (o *DataDto) SetCheckDate(v string)`

SetCheckDate sets CheckDate field to given value.

### HasCheckDate

`func (o *DataDto) HasCheckDate() bool`

HasCheckDate returns a boolean if a field has been set.

### GetRemittanceData

`func (o *DataDto) GetRemittanceData() RemittanceDataDto`

GetRemittanceData returns the RemittanceData field if non-nil, zero value otherwise.

### GetRemittanceDataOk

`func (o *DataDto) GetRemittanceDataOk() (*RemittanceDataDto, bool)`

GetRemittanceDataOk returns a tuple with the RemittanceData field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemittanceData

`func (o *DataDto) SetRemittanceData(v RemittanceDataDto)`

SetRemittanceData sets RemittanceData field to given value.

### HasRemittanceData

`func (o *DataDto) HasRemittanceData() bool`

HasRemittanceData returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



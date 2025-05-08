# PaymentRequestDtoDataRemittanceData

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Headings** | Pointer to [**[]HeadingDto**](HeadingDto.md) |  | [optional] 
**Rows** | Pointer to [**[][]RowDto**]([]RowDto.md) |  | [optional] 

## Methods

### NewPaymentRequestDtoDataRemittanceData

`func NewPaymentRequestDtoDataRemittanceData() *PaymentRequestDtoDataRemittanceData`

NewPaymentRequestDtoDataRemittanceData instantiates a new PaymentRequestDtoDataRemittanceData object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPaymentRequestDtoDataRemittanceDataWithDefaults

`func NewPaymentRequestDtoDataRemittanceDataWithDefaults() *PaymentRequestDtoDataRemittanceData`

NewPaymentRequestDtoDataRemittanceDataWithDefaults instantiates a new PaymentRequestDtoDataRemittanceData object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetHeadings

`func (o *PaymentRequestDtoDataRemittanceData) GetHeadings() []HeadingDto`

GetHeadings returns the Headings field if non-nil, zero value otherwise.

### GetHeadingsOk

`func (o *PaymentRequestDtoDataRemittanceData) GetHeadingsOk() (*[]HeadingDto, bool)`

GetHeadingsOk returns a tuple with the Headings field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHeadings

`func (o *PaymentRequestDtoDataRemittanceData) SetHeadings(v []HeadingDto)`

SetHeadings sets Headings field to given value.

### HasHeadings

`func (o *PaymentRequestDtoDataRemittanceData) HasHeadings() bool`

HasHeadings returns a boolean if a field has been set.

### GetRows

`func (o *PaymentRequestDtoDataRemittanceData) GetRows() [][]RowDto`

GetRows returns the Rows field if non-nil, zero value otherwise.

### GetRowsOk

`func (o *PaymentRequestDtoDataRemittanceData) GetRowsOk() (*[][]RowDto, bool)`

GetRowsOk returns a tuple with the Rows field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRows

`func (o *PaymentRequestDtoDataRemittanceData) SetRows(v [][]RowDto)`

SetRows sets Rows field to given value.

### HasRows

`func (o *PaymentRequestDtoDataRemittanceData) HasRows() bool`

HasRows returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



# QuoteRequestAgent

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**UniqueID** | Pointer to **string** |  | [optional] 
**Email** | Pointer to **string** |  | [optional] 
**Address** | Pointer to [**QuoteRequestInsuredAddress**](QuoteRequestInsuredAddress.md) |  | [optional] 

## Methods

### NewQuoteRequestAgent

`func NewQuoteRequestAgent() *QuoteRequestAgent`

NewQuoteRequestAgent instantiates a new QuoteRequestAgent object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewQuoteRequestAgentWithDefaults

`func NewQuoteRequestAgentWithDefaults() *QuoteRequestAgent`

NewQuoteRequestAgentWithDefaults instantiates a new QuoteRequestAgent object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetUniqueID

`func (o *QuoteRequestAgent) GetUniqueID() string`

GetUniqueID returns the UniqueID field if non-nil, zero value otherwise.

### GetUniqueIDOk

`func (o *QuoteRequestAgent) GetUniqueIDOk() (*string, bool)`

GetUniqueIDOk returns a tuple with the UniqueID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUniqueID

`func (o *QuoteRequestAgent) SetUniqueID(v string)`

SetUniqueID sets UniqueID field to given value.

### HasUniqueID

`func (o *QuoteRequestAgent) HasUniqueID() bool`

HasUniqueID returns a boolean if a field has been set.

### GetEmail

`func (o *QuoteRequestAgent) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *QuoteRequestAgent) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *QuoteRequestAgent) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *QuoteRequestAgent) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### GetAddress

`func (o *QuoteRequestAgent) GetAddress() QuoteRequestInsuredAddress`

GetAddress returns the Address field if non-nil, zero value otherwise.

### GetAddressOk

`func (o *QuoteRequestAgent) GetAddressOk() (*QuoteRequestInsuredAddress, bool)`

GetAddressOk returns a tuple with the Address field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAddress

`func (o *QuoteRequestAgent) SetAddress(v QuoteRequestInsuredAddress)`

SetAddress sets Address field to given value.

### HasAddress

`func (o *QuoteRequestAgent) HasAddress() bool`

HasAddress returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



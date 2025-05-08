# VerifyBankAccountResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**VerificationEntityId** | Pointer to **string** |  | [optional] 
**VerifyingEntity** | Pointer to **string** |  | [optional] 
**VerificationStatus** | Pointer to **string** |  | [optional] 
**StatusReason** | Pointer to **string** |  | [optional] 
**EstimatedVerificationDate** | Pointer to **string** |  | [optional] 
**EventId** | Pointer to **string** |  | [optional] 
**EventType** | Pointer to **string** |  | [optional] 
**BankAccountEntityId** | Pointer to **float32** |  | [optional] 
**BankAccountEntityType** | Pointer to **string** |  | [optional] 
**CreatedOn** | Pointer to **string** |  | [optional] 
**CreatedBy** | Pointer to **string** |  | [optional] 
**ModifiedOn** | Pointer to **string** |  | [optional] 
**ModifiedBy** | Pointer to **string** |  | [optional] 
**HttpResponse** | Pointer to [**VerifyBankAccountResponseHttpResponse**](VerifyBankAccountResponseHttpResponse.md) |  | [optional] 

## Methods

### NewVerifyBankAccountResponse

`func NewVerifyBankAccountResponse() *VerifyBankAccountResponse`

NewVerifyBankAccountResponse instantiates a new VerifyBankAccountResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVerifyBankAccountResponseWithDefaults

`func NewVerifyBankAccountResponseWithDefaults() *VerifyBankAccountResponse`

NewVerifyBankAccountResponseWithDefaults instantiates a new VerifyBankAccountResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *VerifyBankAccountResponse) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *VerifyBankAccountResponse) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *VerifyBankAccountResponse) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *VerifyBankAccountResponse) HasId() bool`

HasId returns a boolean if a field has been set.

### GetVerificationEntityId

`func (o *VerifyBankAccountResponse) GetVerificationEntityId() string`

GetVerificationEntityId returns the VerificationEntityId field if non-nil, zero value otherwise.

### GetVerificationEntityIdOk

`func (o *VerifyBankAccountResponse) GetVerificationEntityIdOk() (*string, bool)`

GetVerificationEntityIdOk returns a tuple with the VerificationEntityId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerificationEntityId

`func (o *VerifyBankAccountResponse) SetVerificationEntityId(v string)`

SetVerificationEntityId sets VerificationEntityId field to given value.

### HasVerificationEntityId

`func (o *VerifyBankAccountResponse) HasVerificationEntityId() bool`

HasVerificationEntityId returns a boolean if a field has been set.

### GetVerifyingEntity

`func (o *VerifyBankAccountResponse) GetVerifyingEntity() string`

GetVerifyingEntity returns the VerifyingEntity field if non-nil, zero value otherwise.

### GetVerifyingEntityOk

`func (o *VerifyBankAccountResponse) GetVerifyingEntityOk() (*string, bool)`

GetVerifyingEntityOk returns a tuple with the VerifyingEntity field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerifyingEntity

`func (o *VerifyBankAccountResponse) SetVerifyingEntity(v string)`

SetVerifyingEntity sets VerifyingEntity field to given value.

### HasVerifyingEntity

`func (o *VerifyBankAccountResponse) HasVerifyingEntity() bool`

HasVerifyingEntity returns a boolean if a field has been set.

### GetVerificationStatus

`func (o *VerifyBankAccountResponse) GetVerificationStatus() string`

GetVerificationStatus returns the VerificationStatus field if non-nil, zero value otherwise.

### GetVerificationStatusOk

`func (o *VerifyBankAccountResponse) GetVerificationStatusOk() (*string, bool)`

GetVerificationStatusOk returns a tuple with the VerificationStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerificationStatus

`func (o *VerifyBankAccountResponse) SetVerificationStatus(v string)`

SetVerificationStatus sets VerificationStatus field to given value.

### HasVerificationStatus

`func (o *VerifyBankAccountResponse) HasVerificationStatus() bool`

HasVerificationStatus returns a boolean if a field has been set.

### GetStatusReason

`func (o *VerifyBankAccountResponse) GetStatusReason() string`

GetStatusReason returns the StatusReason field if non-nil, zero value otherwise.

### GetStatusReasonOk

`func (o *VerifyBankAccountResponse) GetStatusReasonOk() (*string, bool)`

GetStatusReasonOk returns a tuple with the StatusReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetStatusReason

`func (o *VerifyBankAccountResponse) SetStatusReason(v string)`

SetStatusReason sets StatusReason field to given value.

### HasStatusReason

`func (o *VerifyBankAccountResponse) HasStatusReason() bool`

HasStatusReason returns a boolean if a field has been set.

### GetEstimatedVerificationDate

`func (o *VerifyBankAccountResponse) GetEstimatedVerificationDate() string`

GetEstimatedVerificationDate returns the EstimatedVerificationDate field if non-nil, zero value otherwise.

### GetEstimatedVerificationDateOk

`func (o *VerifyBankAccountResponse) GetEstimatedVerificationDateOk() (*string, bool)`

GetEstimatedVerificationDateOk returns a tuple with the EstimatedVerificationDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEstimatedVerificationDate

`func (o *VerifyBankAccountResponse) SetEstimatedVerificationDate(v string)`

SetEstimatedVerificationDate sets EstimatedVerificationDate field to given value.

### HasEstimatedVerificationDate

`func (o *VerifyBankAccountResponse) HasEstimatedVerificationDate() bool`

HasEstimatedVerificationDate returns a boolean if a field has been set.

### GetEventId

`func (o *VerifyBankAccountResponse) GetEventId() string`

GetEventId returns the EventId field if non-nil, zero value otherwise.

### GetEventIdOk

`func (o *VerifyBankAccountResponse) GetEventIdOk() (*string, bool)`

GetEventIdOk returns a tuple with the EventId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventId

`func (o *VerifyBankAccountResponse) SetEventId(v string)`

SetEventId sets EventId field to given value.

### HasEventId

`func (o *VerifyBankAccountResponse) HasEventId() bool`

HasEventId returns a boolean if a field has been set.

### GetEventType

`func (o *VerifyBankAccountResponse) GetEventType() string`

GetEventType returns the EventType field if non-nil, zero value otherwise.

### GetEventTypeOk

`func (o *VerifyBankAccountResponse) GetEventTypeOk() (*string, bool)`

GetEventTypeOk returns a tuple with the EventType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEventType

`func (o *VerifyBankAccountResponse) SetEventType(v string)`

SetEventType sets EventType field to given value.

### HasEventType

`func (o *VerifyBankAccountResponse) HasEventType() bool`

HasEventType returns a boolean if a field has been set.

### GetBankAccountEntityId

`func (o *VerifyBankAccountResponse) GetBankAccountEntityId() float32`

GetBankAccountEntityId returns the BankAccountEntityId field if non-nil, zero value otherwise.

### GetBankAccountEntityIdOk

`func (o *VerifyBankAccountResponse) GetBankAccountEntityIdOk() (*float32, bool)`

GetBankAccountEntityIdOk returns a tuple with the BankAccountEntityId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBankAccountEntityId

`func (o *VerifyBankAccountResponse) SetBankAccountEntityId(v float32)`

SetBankAccountEntityId sets BankAccountEntityId field to given value.

### HasBankAccountEntityId

`func (o *VerifyBankAccountResponse) HasBankAccountEntityId() bool`

HasBankAccountEntityId returns a boolean if a field has been set.

### GetBankAccountEntityType

`func (o *VerifyBankAccountResponse) GetBankAccountEntityType() string`

GetBankAccountEntityType returns the BankAccountEntityType field if non-nil, zero value otherwise.

### GetBankAccountEntityTypeOk

`func (o *VerifyBankAccountResponse) GetBankAccountEntityTypeOk() (*string, bool)`

GetBankAccountEntityTypeOk returns a tuple with the BankAccountEntityType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBankAccountEntityType

`func (o *VerifyBankAccountResponse) SetBankAccountEntityType(v string)`

SetBankAccountEntityType sets BankAccountEntityType field to given value.

### HasBankAccountEntityType

`func (o *VerifyBankAccountResponse) HasBankAccountEntityType() bool`

HasBankAccountEntityType returns a boolean if a field has been set.

### GetCreatedOn

`func (o *VerifyBankAccountResponse) GetCreatedOn() string`

GetCreatedOn returns the CreatedOn field if non-nil, zero value otherwise.

### GetCreatedOnOk

`func (o *VerifyBankAccountResponse) GetCreatedOnOk() (*string, bool)`

GetCreatedOnOk returns a tuple with the CreatedOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedOn

`func (o *VerifyBankAccountResponse) SetCreatedOn(v string)`

SetCreatedOn sets CreatedOn field to given value.

### HasCreatedOn

`func (o *VerifyBankAccountResponse) HasCreatedOn() bool`

HasCreatedOn returns a boolean if a field has been set.

### GetCreatedBy

`func (o *VerifyBankAccountResponse) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *VerifyBankAccountResponse) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *VerifyBankAccountResponse) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *VerifyBankAccountResponse) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.

### GetModifiedOn

`func (o *VerifyBankAccountResponse) GetModifiedOn() string`

GetModifiedOn returns the ModifiedOn field if non-nil, zero value otherwise.

### GetModifiedOnOk

`func (o *VerifyBankAccountResponse) GetModifiedOnOk() (*string, bool)`

GetModifiedOnOk returns a tuple with the ModifiedOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedOn

`func (o *VerifyBankAccountResponse) SetModifiedOn(v string)`

SetModifiedOn sets ModifiedOn field to given value.

### HasModifiedOn

`func (o *VerifyBankAccountResponse) HasModifiedOn() bool`

HasModifiedOn returns a boolean if a field has been set.

### GetModifiedBy

`func (o *VerifyBankAccountResponse) GetModifiedBy() string`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *VerifyBankAccountResponse) GetModifiedByOk() (*string, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *VerifyBankAccountResponse) SetModifiedBy(v string)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *VerifyBankAccountResponse) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.

### GetHttpResponse

`func (o *VerifyBankAccountResponse) GetHttpResponse() VerifyBankAccountResponseHttpResponse`

GetHttpResponse returns the HttpResponse field if non-nil, zero value otherwise.

### GetHttpResponseOk

`func (o *VerifyBankAccountResponse) GetHttpResponseOk() (*VerifyBankAccountResponseHttpResponse, bool)`

GetHttpResponseOk returns a tuple with the HttpResponse field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetHttpResponse

`func (o *VerifyBankAccountResponse) SetHttpResponse(v VerifyBankAccountResponseHttpResponse)`

SetHttpResponse sets HttpResponse field to given value.

### HasHttpResponse

`func (o *VerifyBankAccountResponse) HasHttpResponse() bool`

HasHttpResponse returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



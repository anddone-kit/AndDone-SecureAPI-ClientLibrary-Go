# PageVendorResponseDTODataInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**PaymentBasedId** | Pointer to **string** |  | [optional] 
**LegalEntityType** | Pointer to **string** |  | [optional] 
**MerchantId** | Pointer to **string** |  | [optional] 
**VendorName** | Pointer to **string** |  | [optional] 
**VendorAliasName** | Pointer to **string** |  | [optional] 
**VendorDbName** | Pointer to **string** |  | [optional] 
**PaymentMethodType** | Pointer to **string** |  | [optional] 
**NotificationType** | Pointer to **string** |  | [optional] 
**VendorNotes** | Pointer to **string** |  | [optional] 
**PhoneNumber** | Pointer to **string** |  | [optional] 
**IsMobileNumber** | Pointer to **bool** |  | [optional] 
**Email** | Pointer to **string** |  | [optional] 
**Url** | Pointer to **string** |  | [optional] 
**VendorStatus** | Pointer to **string** |  | [optional] 
**UseSameAsPhysicalAddress** | Pointer to **bool** |  | [optional] 
**PhysicalAddress** | Pointer to [**VendorResponseDTORemittanceAddress**](VendorResponseDTORemittanceAddress.md) |  | [optional] 
**RemittanceAddress** | Pointer to [**VendorResponseDTORemittanceAddress**](VendorResponseDTORemittanceAddress.md) |  | [optional] 
**VerificationResults** | Pointer to [**[]VendorResponseDTOVerificationResultsInner**](VendorResponseDTOVerificationResultsInner.md) |  | [optional] 
**CreatedBy** | Pointer to **string** |  | [optional] 
**ModifiedBy** | Pointer to **string** |  | [optional] 
**CreatedOn** | Pointer to **string** |  | [optional] 
**ModifiedOn** | Pointer to **string** |  | [optional] 
**ApprovedDate** | Pointer to **string** |  | [optional] 
**Template** | Pointer to [**VendorResponseDTOTemplate**](VendorResponseDTOTemplate.md) |  | [optional] 

## Methods

### NewPageVendorResponseDTODataInner

`func NewPageVendorResponseDTODataInner() *PageVendorResponseDTODataInner`

NewPageVendorResponseDTODataInner instantiates a new PageVendorResponseDTODataInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPageVendorResponseDTODataInnerWithDefaults

`func NewPageVendorResponseDTODataInnerWithDefaults() *PageVendorResponseDTODataInner`

NewPageVendorResponseDTODataInnerWithDefaults instantiates a new PageVendorResponseDTODataInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *PageVendorResponseDTODataInner) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *PageVendorResponseDTODataInner) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *PageVendorResponseDTODataInner) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *PageVendorResponseDTODataInner) HasId() bool`

HasId returns a boolean if a field has been set.

### GetPaymentBasedId

`func (o *PageVendorResponseDTODataInner) GetPaymentBasedId() string`

GetPaymentBasedId returns the PaymentBasedId field if non-nil, zero value otherwise.

### GetPaymentBasedIdOk

`func (o *PageVendorResponseDTODataInner) GetPaymentBasedIdOk() (*string, bool)`

GetPaymentBasedIdOk returns a tuple with the PaymentBasedId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentBasedId

`func (o *PageVendorResponseDTODataInner) SetPaymentBasedId(v string)`

SetPaymentBasedId sets PaymentBasedId field to given value.

### HasPaymentBasedId

`func (o *PageVendorResponseDTODataInner) HasPaymentBasedId() bool`

HasPaymentBasedId returns a boolean if a field has been set.

### GetLegalEntityType

`func (o *PageVendorResponseDTODataInner) GetLegalEntityType() string`

GetLegalEntityType returns the LegalEntityType field if non-nil, zero value otherwise.

### GetLegalEntityTypeOk

`func (o *PageVendorResponseDTODataInner) GetLegalEntityTypeOk() (*string, bool)`

GetLegalEntityTypeOk returns a tuple with the LegalEntityType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLegalEntityType

`func (o *PageVendorResponseDTODataInner) SetLegalEntityType(v string)`

SetLegalEntityType sets LegalEntityType field to given value.

### HasLegalEntityType

`func (o *PageVendorResponseDTODataInner) HasLegalEntityType() bool`

HasLegalEntityType returns a boolean if a field has been set.

### GetMerchantId

`func (o *PageVendorResponseDTODataInner) GetMerchantId() string`

GetMerchantId returns the MerchantId field if non-nil, zero value otherwise.

### GetMerchantIdOk

`func (o *PageVendorResponseDTODataInner) GetMerchantIdOk() (*string, bool)`

GetMerchantIdOk returns a tuple with the MerchantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMerchantId

`func (o *PageVendorResponseDTODataInner) SetMerchantId(v string)`

SetMerchantId sets MerchantId field to given value.

### HasMerchantId

`func (o *PageVendorResponseDTODataInner) HasMerchantId() bool`

HasMerchantId returns a boolean if a field has been set.

### GetVendorName

`func (o *PageVendorResponseDTODataInner) GetVendorName() string`

GetVendorName returns the VendorName field if non-nil, zero value otherwise.

### GetVendorNameOk

`func (o *PageVendorResponseDTODataInner) GetVendorNameOk() (*string, bool)`

GetVendorNameOk returns a tuple with the VendorName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendorName

`func (o *PageVendorResponseDTODataInner) SetVendorName(v string)`

SetVendorName sets VendorName field to given value.

### HasVendorName

`func (o *PageVendorResponseDTODataInner) HasVendorName() bool`

HasVendorName returns a boolean if a field has been set.

### GetVendorAliasName

`func (o *PageVendorResponseDTODataInner) GetVendorAliasName() string`

GetVendorAliasName returns the VendorAliasName field if non-nil, zero value otherwise.

### GetVendorAliasNameOk

`func (o *PageVendorResponseDTODataInner) GetVendorAliasNameOk() (*string, bool)`

GetVendorAliasNameOk returns a tuple with the VendorAliasName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendorAliasName

`func (o *PageVendorResponseDTODataInner) SetVendorAliasName(v string)`

SetVendorAliasName sets VendorAliasName field to given value.

### HasVendorAliasName

`func (o *PageVendorResponseDTODataInner) HasVendorAliasName() bool`

HasVendorAliasName returns a boolean if a field has been set.

### GetVendorDbName

`func (o *PageVendorResponseDTODataInner) GetVendorDbName() string`

GetVendorDbName returns the VendorDbName field if non-nil, zero value otherwise.

### GetVendorDbNameOk

`func (o *PageVendorResponseDTODataInner) GetVendorDbNameOk() (*string, bool)`

GetVendorDbNameOk returns a tuple with the VendorDbName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendorDbName

`func (o *PageVendorResponseDTODataInner) SetVendorDbName(v string)`

SetVendorDbName sets VendorDbName field to given value.

### HasVendorDbName

`func (o *PageVendorResponseDTODataInner) HasVendorDbName() bool`

HasVendorDbName returns a boolean if a field has been set.

### GetPaymentMethodType

`func (o *PageVendorResponseDTODataInner) GetPaymentMethodType() string`

GetPaymentMethodType returns the PaymentMethodType field if non-nil, zero value otherwise.

### GetPaymentMethodTypeOk

`func (o *PageVendorResponseDTODataInner) GetPaymentMethodTypeOk() (*string, bool)`

GetPaymentMethodTypeOk returns a tuple with the PaymentMethodType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentMethodType

`func (o *PageVendorResponseDTODataInner) SetPaymentMethodType(v string)`

SetPaymentMethodType sets PaymentMethodType field to given value.

### HasPaymentMethodType

`func (o *PageVendorResponseDTODataInner) HasPaymentMethodType() bool`

HasPaymentMethodType returns a boolean if a field has been set.

### GetNotificationType

`func (o *PageVendorResponseDTODataInner) GetNotificationType() string`

GetNotificationType returns the NotificationType field if non-nil, zero value otherwise.

### GetNotificationTypeOk

`func (o *PageVendorResponseDTODataInner) GetNotificationTypeOk() (*string, bool)`

GetNotificationTypeOk returns a tuple with the NotificationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotificationType

`func (o *PageVendorResponseDTODataInner) SetNotificationType(v string)`

SetNotificationType sets NotificationType field to given value.

### HasNotificationType

`func (o *PageVendorResponseDTODataInner) HasNotificationType() bool`

HasNotificationType returns a boolean if a field has been set.

### GetVendorNotes

`func (o *PageVendorResponseDTODataInner) GetVendorNotes() string`

GetVendorNotes returns the VendorNotes field if non-nil, zero value otherwise.

### GetVendorNotesOk

`func (o *PageVendorResponseDTODataInner) GetVendorNotesOk() (*string, bool)`

GetVendorNotesOk returns a tuple with the VendorNotes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendorNotes

`func (o *PageVendorResponseDTODataInner) SetVendorNotes(v string)`

SetVendorNotes sets VendorNotes field to given value.

### HasVendorNotes

`func (o *PageVendorResponseDTODataInner) HasVendorNotes() bool`

HasVendorNotes returns a boolean if a field has been set.

### GetPhoneNumber

`func (o *PageVendorResponseDTODataInner) GetPhoneNumber() string`

GetPhoneNumber returns the PhoneNumber field if non-nil, zero value otherwise.

### GetPhoneNumberOk

`func (o *PageVendorResponseDTODataInner) GetPhoneNumberOk() (*string, bool)`

GetPhoneNumberOk returns a tuple with the PhoneNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhoneNumber

`func (o *PageVendorResponseDTODataInner) SetPhoneNumber(v string)`

SetPhoneNumber sets PhoneNumber field to given value.

### HasPhoneNumber

`func (o *PageVendorResponseDTODataInner) HasPhoneNumber() bool`

HasPhoneNumber returns a boolean if a field has been set.

### GetIsMobileNumber

`func (o *PageVendorResponseDTODataInner) GetIsMobileNumber() bool`

GetIsMobileNumber returns the IsMobileNumber field if non-nil, zero value otherwise.

### GetIsMobileNumberOk

`func (o *PageVendorResponseDTODataInner) GetIsMobileNumberOk() (*bool, bool)`

GetIsMobileNumberOk returns a tuple with the IsMobileNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsMobileNumber

`func (o *PageVendorResponseDTODataInner) SetIsMobileNumber(v bool)`

SetIsMobileNumber sets IsMobileNumber field to given value.

### HasIsMobileNumber

`func (o *PageVendorResponseDTODataInner) HasIsMobileNumber() bool`

HasIsMobileNumber returns a boolean if a field has been set.

### GetEmail

`func (o *PageVendorResponseDTODataInner) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *PageVendorResponseDTODataInner) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *PageVendorResponseDTODataInner) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *PageVendorResponseDTODataInner) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### GetUrl

`func (o *PageVendorResponseDTODataInner) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *PageVendorResponseDTODataInner) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *PageVendorResponseDTODataInner) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *PageVendorResponseDTODataInner) HasUrl() bool`

HasUrl returns a boolean if a field has been set.

### GetVendorStatus

`func (o *PageVendorResponseDTODataInner) GetVendorStatus() string`

GetVendorStatus returns the VendorStatus field if non-nil, zero value otherwise.

### GetVendorStatusOk

`func (o *PageVendorResponseDTODataInner) GetVendorStatusOk() (*string, bool)`

GetVendorStatusOk returns a tuple with the VendorStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendorStatus

`func (o *PageVendorResponseDTODataInner) SetVendorStatus(v string)`

SetVendorStatus sets VendorStatus field to given value.

### HasVendorStatus

`func (o *PageVendorResponseDTODataInner) HasVendorStatus() bool`

HasVendorStatus returns a boolean if a field has been set.

### GetUseSameAsPhysicalAddress

`func (o *PageVendorResponseDTODataInner) GetUseSameAsPhysicalAddress() bool`

GetUseSameAsPhysicalAddress returns the UseSameAsPhysicalAddress field if non-nil, zero value otherwise.

### GetUseSameAsPhysicalAddressOk

`func (o *PageVendorResponseDTODataInner) GetUseSameAsPhysicalAddressOk() (*bool, bool)`

GetUseSameAsPhysicalAddressOk returns a tuple with the UseSameAsPhysicalAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseSameAsPhysicalAddress

`func (o *PageVendorResponseDTODataInner) SetUseSameAsPhysicalAddress(v bool)`

SetUseSameAsPhysicalAddress sets UseSameAsPhysicalAddress field to given value.

### HasUseSameAsPhysicalAddress

`func (o *PageVendorResponseDTODataInner) HasUseSameAsPhysicalAddress() bool`

HasUseSameAsPhysicalAddress returns a boolean if a field has been set.

### GetPhysicalAddress

`func (o *PageVendorResponseDTODataInner) GetPhysicalAddress() VendorResponseDTORemittanceAddress`

GetPhysicalAddress returns the PhysicalAddress field if non-nil, zero value otherwise.

### GetPhysicalAddressOk

`func (o *PageVendorResponseDTODataInner) GetPhysicalAddressOk() (*VendorResponseDTORemittanceAddress, bool)`

GetPhysicalAddressOk returns a tuple with the PhysicalAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhysicalAddress

`func (o *PageVendorResponseDTODataInner) SetPhysicalAddress(v VendorResponseDTORemittanceAddress)`

SetPhysicalAddress sets PhysicalAddress field to given value.

### HasPhysicalAddress

`func (o *PageVendorResponseDTODataInner) HasPhysicalAddress() bool`

HasPhysicalAddress returns a boolean if a field has been set.

### GetRemittanceAddress

`func (o *PageVendorResponseDTODataInner) GetRemittanceAddress() VendorResponseDTORemittanceAddress`

GetRemittanceAddress returns the RemittanceAddress field if non-nil, zero value otherwise.

### GetRemittanceAddressOk

`func (o *PageVendorResponseDTODataInner) GetRemittanceAddressOk() (*VendorResponseDTORemittanceAddress, bool)`

GetRemittanceAddressOk returns a tuple with the RemittanceAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemittanceAddress

`func (o *PageVendorResponseDTODataInner) SetRemittanceAddress(v VendorResponseDTORemittanceAddress)`

SetRemittanceAddress sets RemittanceAddress field to given value.

### HasRemittanceAddress

`func (o *PageVendorResponseDTODataInner) HasRemittanceAddress() bool`

HasRemittanceAddress returns a boolean if a field has been set.

### GetVerificationResults

`func (o *PageVendorResponseDTODataInner) GetVerificationResults() []VendorResponseDTOVerificationResultsInner`

GetVerificationResults returns the VerificationResults field if non-nil, zero value otherwise.

### GetVerificationResultsOk

`func (o *PageVendorResponseDTODataInner) GetVerificationResultsOk() (*[]VendorResponseDTOVerificationResultsInner, bool)`

GetVerificationResultsOk returns a tuple with the VerificationResults field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerificationResults

`func (o *PageVendorResponseDTODataInner) SetVerificationResults(v []VendorResponseDTOVerificationResultsInner)`

SetVerificationResults sets VerificationResults field to given value.

### HasVerificationResults

`func (o *PageVendorResponseDTODataInner) HasVerificationResults() bool`

HasVerificationResults returns a boolean if a field has been set.

### GetCreatedBy

`func (o *PageVendorResponseDTODataInner) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *PageVendorResponseDTODataInner) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *PageVendorResponseDTODataInner) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *PageVendorResponseDTODataInner) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.

### GetModifiedBy

`func (o *PageVendorResponseDTODataInner) GetModifiedBy() string`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *PageVendorResponseDTODataInner) GetModifiedByOk() (*string, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *PageVendorResponseDTODataInner) SetModifiedBy(v string)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *PageVendorResponseDTODataInner) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.

### GetCreatedOn

`func (o *PageVendorResponseDTODataInner) GetCreatedOn() string`

GetCreatedOn returns the CreatedOn field if non-nil, zero value otherwise.

### GetCreatedOnOk

`func (o *PageVendorResponseDTODataInner) GetCreatedOnOk() (*string, bool)`

GetCreatedOnOk returns a tuple with the CreatedOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedOn

`func (o *PageVendorResponseDTODataInner) SetCreatedOn(v string)`

SetCreatedOn sets CreatedOn field to given value.

### HasCreatedOn

`func (o *PageVendorResponseDTODataInner) HasCreatedOn() bool`

HasCreatedOn returns a boolean if a field has been set.

### GetModifiedOn

`func (o *PageVendorResponseDTODataInner) GetModifiedOn() string`

GetModifiedOn returns the ModifiedOn field if non-nil, zero value otherwise.

### GetModifiedOnOk

`func (o *PageVendorResponseDTODataInner) GetModifiedOnOk() (*string, bool)`

GetModifiedOnOk returns a tuple with the ModifiedOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedOn

`func (o *PageVendorResponseDTODataInner) SetModifiedOn(v string)`

SetModifiedOn sets ModifiedOn field to given value.

### HasModifiedOn

`func (o *PageVendorResponseDTODataInner) HasModifiedOn() bool`

HasModifiedOn returns a boolean if a field has been set.

### GetApprovedDate

`func (o *PageVendorResponseDTODataInner) GetApprovedDate() string`

GetApprovedDate returns the ApprovedDate field if non-nil, zero value otherwise.

### GetApprovedDateOk

`func (o *PageVendorResponseDTODataInner) GetApprovedDateOk() (*string, bool)`

GetApprovedDateOk returns a tuple with the ApprovedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApprovedDate

`func (o *PageVendorResponseDTODataInner) SetApprovedDate(v string)`

SetApprovedDate sets ApprovedDate field to given value.

### HasApprovedDate

`func (o *PageVendorResponseDTODataInner) HasApprovedDate() bool`

HasApprovedDate returns a boolean if a field has been set.

### GetTemplate

`func (o *PageVendorResponseDTODataInner) GetTemplate() VendorResponseDTOTemplate`

GetTemplate returns the Template field if non-nil, zero value otherwise.

### GetTemplateOk

`func (o *PageVendorResponseDTODataInner) GetTemplateOk() (*VendorResponseDTOTemplate, bool)`

GetTemplateOk returns a tuple with the Template field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplate

`func (o *PageVendorResponseDTODataInner) SetTemplate(v VendorResponseDTOTemplate)`

SetTemplate sets Template field to given value.

### HasTemplate

`func (o *PageVendorResponseDTODataInner) HasTemplate() bool`

HasTemplate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



# VendorResponseDTO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** |  | [optional] 
**PaymentBasedId** | Pointer to **string** |  | [optional] 
**LegalEntityType** | Pointer to **string** |  | [optional] 
**MerchantId** | Pointer to **string** |  | [optional] 
**VendorName** | Pointer to **string** |  | [optional] 
**VendorAliasName** | Pointer to **string** |  | [optional] 
**VendorDbName** | Pointer to **string** | Database name of the vendor | [optional] 
**PaymentMethodType** | Pointer to **string** |  | [optional] 
**NotificationType** | Pointer to **string** |  | [optional] 
**VendorNotes** | Pointer to **string** |  | [optional] 
**PhoneNumber** | Pointer to **string** |  | [optional] 
**IsMobileNumber** | Pointer to **bool** |  | [optional] 
**Email** | Pointer to **string** |  | [optional] 
**Url** | Pointer to **string** |  | [optional] 
**VendorStatus** | Pointer to **string** |  | [optional] 
**UseSameAsPhysicalAddress** | Pointer to **bool** |  | [optional] 
**RemittanceAddress** | Pointer to [**VendorResponseDTORemittanceAddress**](VendorResponseDTORemittanceAddress.md) |  | [optional] 
**PhysicalAddress** | Pointer to [**VendorResponseDTORemittanceAddress**](VendorResponseDTORemittanceAddress.md) |  | [optional] 
**VerificationResults** | Pointer to [**[]VendorResponseDTOVerificationResultsInner**](VendorResponseDTOVerificationResultsInner.md) |  | [optional] 
**CreatedBy** | Pointer to **string** |  | [optional] 
**ModifiedBy** | Pointer to **string** |  | [optional] 
**CreatedOn** | Pointer to **string** |  | [optional] 
**ModifiedOn** | Pointer to **string** |  | [optional] 
**ApprovedDate** | Pointer to **string** |  | [optional] 
**Template** | Pointer to [**VendorResponseDTOTemplate**](VendorResponseDTOTemplate.md) |  | [optional] 

## Methods

### NewVendorResponseDTO

`func NewVendorResponseDTO() *VendorResponseDTO`

NewVendorResponseDTO instantiates a new VendorResponseDTO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewVendorResponseDTOWithDefaults

`func NewVendorResponseDTOWithDefaults() *VendorResponseDTO`

NewVendorResponseDTOWithDefaults instantiates a new VendorResponseDTO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *VendorResponseDTO) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *VendorResponseDTO) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *VendorResponseDTO) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *VendorResponseDTO) HasId() bool`

HasId returns a boolean if a field has been set.

### GetPaymentBasedId

`func (o *VendorResponseDTO) GetPaymentBasedId() string`

GetPaymentBasedId returns the PaymentBasedId field if non-nil, zero value otherwise.

### GetPaymentBasedIdOk

`func (o *VendorResponseDTO) GetPaymentBasedIdOk() (*string, bool)`

GetPaymentBasedIdOk returns a tuple with the PaymentBasedId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentBasedId

`func (o *VendorResponseDTO) SetPaymentBasedId(v string)`

SetPaymentBasedId sets PaymentBasedId field to given value.

### HasPaymentBasedId

`func (o *VendorResponseDTO) HasPaymentBasedId() bool`

HasPaymentBasedId returns a boolean if a field has been set.

### GetLegalEntityType

`func (o *VendorResponseDTO) GetLegalEntityType() string`

GetLegalEntityType returns the LegalEntityType field if non-nil, zero value otherwise.

### GetLegalEntityTypeOk

`func (o *VendorResponseDTO) GetLegalEntityTypeOk() (*string, bool)`

GetLegalEntityTypeOk returns a tuple with the LegalEntityType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLegalEntityType

`func (o *VendorResponseDTO) SetLegalEntityType(v string)`

SetLegalEntityType sets LegalEntityType field to given value.

### HasLegalEntityType

`func (o *VendorResponseDTO) HasLegalEntityType() bool`

HasLegalEntityType returns a boolean if a field has been set.

### GetMerchantId

`func (o *VendorResponseDTO) GetMerchantId() string`

GetMerchantId returns the MerchantId field if non-nil, zero value otherwise.

### GetMerchantIdOk

`func (o *VendorResponseDTO) GetMerchantIdOk() (*string, bool)`

GetMerchantIdOk returns a tuple with the MerchantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMerchantId

`func (o *VendorResponseDTO) SetMerchantId(v string)`

SetMerchantId sets MerchantId field to given value.

### HasMerchantId

`func (o *VendorResponseDTO) HasMerchantId() bool`

HasMerchantId returns a boolean if a field has been set.

### GetVendorName

`func (o *VendorResponseDTO) GetVendorName() string`

GetVendorName returns the VendorName field if non-nil, zero value otherwise.

### GetVendorNameOk

`func (o *VendorResponseDTO) GetVendorNameOk() (*string, bool)`

GetVendorNameOk returns a tuple with the VendorName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendorName

`func (o *VendorResponseDTO) SetVendorName(v string)`

SetVendorName sets VendorName field to given value.

### HasVendorName

`func (o *VendorResponseDTO) HasVendorName() bool`

HasVendorName returns a boolean if a field has been set.

### GetVendorAliasName

`func (o *VendorResponseDTO) GetVendorAliasName() string`

GetVendorAliasName returns the VendorAliasName field if non-nil, zero value otherwise.

### GetVendorAliasNameOk

`func (o *VendorResponseDTO) GetVendorAliasNameOk() (*string, bool)`

GetVendorAliasNameOk returns a tuple with the VendorAliasName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendorAliasName

`func (o *VendorResponseDTO) SetVendorAliasName(v string)`

SetVendorAliasName sets VendorAliasName field to given value.

### HasVendorAliasName

`func (o *VendorResponseDTO) HasVendorAliasName() bool`

HasVendorAliasName returns a boolean if a field has been set.

### GetVendorDbName

`func (o *VendorResponseDTO) GetVendorDbName() string`

GetVendorDbName returns the VendorDbName field if non-nil, zero value otherwise.

### GetVendorDbNameOk

`func (o *VendorResponseDTO) GetVendorDbNameOk() (*string, bool)`

GetVendorDbNameOk returns a tuple with the VendorDbName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendorDbName

`func (o *VendorResponseDTO) SetVendorDbName(v string)`

SetVendorDbName sets VendorDbName field to given value.

### HasVendorDbName

`func (o *VendorResponseDTO) HasVendorDbName() bool`

HasVendorDbName returns a boolean if a field has been set.

### GetPaymentMethodType

`func (o *VendorResponseDTO) GetPaymentMethodType() string`

GetPaymentMethodType returns the PaymentMethodType field if non-nil, zero value otherwise.

### GetPaymentMethodTypeOk

`func (o *VendorResponseDTO) GetPaymentMethodTypeOk() (*string, bool)`

GetPaymentMethodTypeOk returns a tuple with the PaymentMethodType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentMethodType

`func (o *VendorResponseDTO) SetPaymentMethodType(v string)`

SetPaymentMethodType sets PaymentMethodType field to given value.

### HasPaymentMethodType

`func (o *VendorResponseDTO) HasPaymentMethodType() bool`

HasPaymentMethodType returns a boolean if a field has been set.

### GetNotificationType

`func (o *VendorResponseDTO) GetNotificationType() string`

GetNotificationType returns the NotificationType field if non-nil, zero value otherwise.

### GetNotificationTypeOk

`func (o *VendorResponseDTO) GetNotificationTypeOk() (*string, bool)`

GetNotificationTypeOk returns a tuple with the NotificationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotificationType

`func (o *VendorResponseDTO) SetNotificationType(v string)`

SetNotificationType sets NotificationType field to given value.

### HasNotificationType

`func (o *VendorResponseDTO) HasNotificationType() bool`

HasNotificationType returns a boolean if a field has been set.

### GetVendorNotes

`func (o *VendorResponseDTO) GetVendorNotes() string`

GetVendorNotes returns the VendorNotes field if non-nil, zero value otherwise.

### GetVendorNotesOk

`func (o *VendorResponseDTO) GetVendorNotesOk() (*string, bool)`

GetVendorNotesOk returns a tuple with the VendorNotes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendorNotes

`func (o *VendorResponseDTO) SetVendorNotes(v string)`

SetVendorNotes sets VendorNotes field to given value.

### HasVendorNotes

`func (o *VendorResponseDTO) HasVendorNotes() bool`

HasVendorNotes returns a boolean if a field has been set.

### GetPhoneNumber

`func (o *VendorResponseDTO) GetPhoneNumber() string`

GetPhoneNumber returns the PhoneNumber field if non-nil, zero value otherwise.

### GetPhoneNumberOk

`func (o *VendorResponseDTO) GetPhoneNumberOk() (*string, bool)`

GetPhoneNumberOk returns a tuple with the PhoneNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhoneNumber

`func (o *VendorResponseDTO) SetPhoneNumber(v string)`

SetPhoneNumber sets PhoneNumber field to given value.

### HasPhoneNumber

`func (o *VendorResponseDTO) HasPhoneNumber() bool`

HasPhoneNumber returns a boolean if a field has been set.

### GetIsMobileNumber

`func (o *VendorResponseDTO) GetIsMobileNumber() bool`

GetIsMobileNumber returns the IsMobileNumber field if non-nil, zero value otherwise.

### GetIsMobileNumberOk

`func (o *VendorResponseDTO) GetIsMobileNumberOk() (*bool, bool)`

GetIsMobileNumberOk returns a tuple with the IsMobileNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsMobileNumber

`func (o *VendorResponseDTO) SetIsMobileNumber(v bool)`

SetIsMobileNumber sets IsMobileNumber field to given value.

### HasIsMobileNumber

`func (o *VendorResponseDTO) HasIsMobileNumber() bool`

HasIsMobileNumber returns a boolean if a field has been set.

### GetEmail

`func (o *VendorResponseDTO) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *VendorResponseDTO) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *VendorResponseDTO) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *VendorResponseDTO) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### GetUrl

`func (o *VendorResponseDTO) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *VendorResponseDTO) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *VendorResponseDTO) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *VendorResponseDTO) HasUrl() bool`

HasUrl returns a boolean if a field has been set.

### GetVendorStatus

`func (o *VendorResponseDTO) GetVendorStatus() string`

GetVendorStatus returns the VendorStatus field if non-nil, zero value otherwise.

### GetVendorStatusOk

`func (o *VendorResponseDTO) GetVendorStatusOk() (*string, bool)`

GetVendorStatusOk returns a tuple with the VendorStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendorStatus

`func (o *VendorResponseDTO) SetVendorStatus(v string)`

SetVendorStatus sets VendorStatus field to given value.

### HasVendorStatus

`func (o *VendorResponseDTO) HasVendorStatus() bool`

HasVendorStatus returns a boolean if a field has been set.

### GetUseSameAsPhysicalAddress

`func (o *VendorResponseDTO) GetUseSameAsPhysicalAddress() bool`

GetUseSameAsPhysicalAddress returns the UseSameAsPhysicalAddress field if non-nil, zero value otherwise.

### GetUseSameAsPhysicalAddressOk

`func (o *VendorResponseDTO) GetUseSameAsPhysicalAddressOk() (*bool, bool)`

GetUseSameAsPhysicalAddressOk returns a tuple with the UseSameAsPhysicalAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseSameAsPhysicalAddress

`func (o *VendorResponseDTO) SetUseSameAsPhysicalAddress(v bool)`

SetUseSameAsPhysicalAddress sets UseSameAsPhysicalAddress field to given value.

### HasUseSameAsPhysicalAddress

`func (o *VendorResponseDTO) HasUseSameAsPhysicalAddress() bool`

HasUseSameAsPhysicalAddress returns a boolean if a field has been set.

### GetRemittanceAddress

`func (o *VendorResponseDTO) GetRemittanceAddress() VendorResponseDTORemittanceAddress`

GetRemittanceAddress returns the RemittanceAddress field if non-nil, zero value otherwise.

### GetRemittanceAddressOk

`func (o *VendorResponseDTO) GetRemittanceAddressOk() (*VendorResponseDTORemittanceAddress, bool)`

GetRemittanceAddressOk returns a tuple with the RemittanceAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemittanceAddress

`func (o *VendorResponseDTO) SetRemittanceAddress(v VendorResponseDTORemittanceAddress)`

SetRemittanceAddress sets RemittanceAddress field to given value.

### HasRemittanceAddress

`func (o *VendorResponseDTO) HasRemittanceAddress() bool`

HasRemittanceAddress returns a boolean if a field has been set.

### GetPhysicalAddress

`func (o *VendorResponseDTO) GetPhysicalAddress() VendorResponseDTORemittanceAddress`

GetPhysicalAddress returns the PhysicalAddress field if non-nil, zero value otherwise.

### GetPhysicalAddressOk

`func (o *VendorResponseDTO) GetPhysicalAddressOk() (*VendorResponseDTORemittanceAddress, bool)`

GetPhysicalAddressOk returns a tuple with the PhysicalAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhysicalAddress

`func (o *VendorResponseDTO) SetPhysicalAddress(v VendorResponseDTORemittanceAddress)`

SetPhysicalAddress sets PhysicalAddress field to given value.

### HasPhysicalAddress

`func (o *VendorResponseDTO) HasPhysicalAddress() bool`

HasPhysicalAddress returns a boolean if a field has been set.

### GetVerificationResults

`func (o *VendorResponseDTO) GetVerificationResults() []VendorResponseDTOVerificationResultsInner`

GetVerificationResults returns the VerificationResults field if non-nil, zero value otherwise.

### GetVerificationResultsOk

`func (o *VendorResponseDTO) GetVerificationResultsOk() (*[]VendorResponseDTOVerificationResultsInner, bool)`

GetVerificationResultsOk returns a tuple with the VerificationResults field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerificationResults

`func (o *VendorResponseDTO) SetVerificationResults(v []VendorResponseDTOVerificationResultsInner)`

SetVerificationResults sets VerificationResults field to given value.

### HasVerificationResults

`func (o *VendorResponseDTO) HasVerificationResults() bool`

HasVerificationResults returns a boolean if a field has been set.

### GetCreatedBy

`func (o *VendorResponseDTO) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *VendorResponseDTO) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *VendorResponseDTO) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *VendorResponseDTO) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.

### GetModifiedBy

`func (o *VendorResponseDTO) GetModifiedBy() string`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *VendorResponseDTO) GetModifiedByOk() (*string, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *VendorResponseDTO) SetModifiedBy(v string)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *VendorResponseDTO) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.

### GetCreatedOn

`func (o *VendorResponseDTO) GetCreatedOn() string`

GetCreatedOn returns the CreatedOn field if non-nil, zero value otherwise.

### GetCreatedOnOk

`func (o *VendorResponseDTO) GetCreatedOnOk() (*string, bool)`

GetCreatedOnOk returns a tuple with the CreatedOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedOn

`func (o *VendorResponseDTO) SetCreatedOn(v string)`

SetCreatedOn sets CreatedOn field to given value.

### HasCreatedOn

`func (o *VendorResponseDTO) HasCreatedOn() bool`

HasCreatedOn returns a boolean if a field has been set.

### GetModifiedOn

`func (o *VendorResponseDTO) GetModifiedOn() string`

GetModifiedOn returns the ModifiedOn field if non-nil, zero value otherwise.

### GetModifiedOnOk

`func (o *VendorResponseDTO) GetModifiedOnOk() (*string, bool)`

GetModifiedOnOk returns a tuple with the ModifiedOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedOn

`func (o *VendorResponseDTO) SetModifiedOn(v string)`

SetModifiedOn sets ModifiedOn field to given value.

### HasModifiedOn

`func (o *VendorResponseDTO) HasModifiedOn() bool`

HasModifiedOn returns a boolean if a field has been set.

### GetApprovedDate

`func (o *VendorResponseDTO) GetApprovedDate() string`

GetApprovedDate returns the ApprovedDate field if non-nil, zero value otherwise.

### GetApprovedDateOk

`func (o *VendorResponseDTO) GetApprovedDateOk() (*string, bool)`

GetApprovedDateOk returns a tuple with the ApprovedDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApprovedDate

`func (o *VendorResponseDTO) SetApprovedDate(v string)`

SetApprovedDate sets ApprovedDate field to given value.

### HasApprovedDate

`func (o *VendorResponseDTO) HasApprovedDate() bool`

HasApprovedDate returns a boolean if a field has been set.

### GetTemplate

`func (o *VendorResponseDTO) GetTemplate() VendorResponseDTOTemplate`

GetTemplate returns the Template field if non-nil, zero value otherwise.

### GetTemplateOk

`func (o *VendorResponseDTO) GetTemplateOk() (*VendorResponseDTOTemplate, bool)`

GetTemplateOk returns a tuple with the Template field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTemplate

`func (o *VendorResponseDTO) SetTemplate(v VendorResponseDTOTemplate)`

SetTemplate sets Template field to given value.

### HasTemplate

`func (o *VendorResponseDTO) HasTemplate() bool`

HasTemplate returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



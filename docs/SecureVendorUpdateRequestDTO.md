# SecureVendorUpdateRequestDTO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**VendorId** | **string** |  | 
**VendorName** | Pointer to **string** |  | [optional] 
**VendorAliasName** | Pointer to **string** |  | [optional] 
**VendorDbName** | Pointer to **string** | Database name of the vendor | [optional] 
**LegalEntityType** | Pointer to **string** |  | [optional] 
**PaymentMethodType** | Pointer to **string** |  | [optional] 
**NotificationType** | Pointer to **string** |  | [optional] 
**VendorNotes** | Pointer to **string** |  | [optional] 
**PhoneNumber** | Pointer to **string** |  | [optional] 
**IsMobileNumber** | Pointer to **bool** |  | [optional] 
**UseSameAsPhysicalAddress** | Pointer to **bool** |  | [optional] 
**Email** | Pointer to **string** |  | [optional] 
**Url** | Pointer to **string** |  | [optional] 
**RemittanceAddress** | Pointer to [**SecureVendorUpdateRequestDTORemittanceAddress**](SecureVendorUpdateRequestDTORemittanceAddress.md) |  | [optional] 
**PhysicalAddress** | Pointer to [**SecureVendorUpdateRequestDTORemittanceAddress**](SecureVendorUpdateRequestDTORemittanceAddress.md) |  | [optional] 

## Methods

### NewSecureVendorUpdateRequestDTO

`func NewSecureVendorUpdateRequestDTO(vendorId string, ) *SecureVendorUpdateRequestDTO`

NewSecureVendorUpdateRequestDTO instantiates a new SecureVendorUpdateRequestDTO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecureVendorUpdateRequestDTOWithDefaults

`func NewSecureVendorUpdateRequestDTOWithDefaults() *SecureVendorUpdateRequestDTO`

NewSecureVendorUpdateRequestDTOWithDefaults instantiates a new SecureVendorUpdateRequestDTO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetVendorId

`func (o *SecureVendorUpdateRequestDTO) GetVendorId() string`

GetVendorId returns the VendorId field if non-nil, zero value otherwise.

### GetVendorIdOk

`func (o *SecureVendorUpdateRequestDTO) GetVendorIdOk() (*string, bool)`

GetVendorIdOk returns a tuple with the VendorId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendorId

`func (o *SecureVendorUpdateRequestDTO) SetVendorId(v string)`

SetVendorId sets VendorId field to given value.


### GetVendorName

`func (o *SecureVendorUpdateRequestDTO) GetVendorName() string`

GetVendorName returns the VendorName field if non-nil, zero value otherwise.

### GetVendorNameOk

`func (o *SecureVendorUpdateRequestDTO) GetVendorNameOk() (*string, bool)`

GetVendorNameOk returns a tuple with the VendorName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendorName

`func (o *SecureVendorUpdateRequestDTO) SetVendorName(v string)`

SetVendorName sets VendorName field to given value.

### HasVendorName

`func (o *SecureVendorUpdateRequestDTO) HasVendorName() bool`

HasVendorName returns a boolean if a field has been set.

### GetVendorAliasName

`func (o *SecureVendorUpdateRequestDTO) GetVendorAliasName() string`

GetVendorAliasName returns the VendorAliasName field if non-nil, zero value otherwise.

### GetVendorAliasNameOk

`func (o *SecureVendorUpdateRequestDTO) GetVendorAliasNameOk() (*string, bool)`

GetVendorAliasNameOk returns a tuple with the VendorAliasName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendorAliasName

`func (o *SecureVendorUpdateRequestDTO) SetVendorAliasName(v string)`

SetVendorAliasName sets VendorAliasName field to given value.

### HasVendorAliasName

`func (o *SecureVendorUpdateRequestDTO) HasVendorAliasName() bool`

HasVendorAliasName returns a boolean if a field has been set.

### GetVendorDbName

`func (o *SecureVendorUpdateRequestDTO) GetVendorDbName() string`

GetVendorDbName returns the VendorDbName field if non-nil, zero value otherwise.

### GetVendorDbNameOk

`func (o *SecureVendorUpdateRequestDTO) GetVendorDbNameOk() (*string, bool)`

GetVendorDbNameOk returns a tuple with the VendorDbName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendorDbName

`func (o *SecureVendorUpdateRequestDTO) SetVendorDbName(v string)`

SetVendorDbName sets VendorDbName field to given value.

### HasVendorDbName

`func (o *SecureVendorUpdateRequestDTO) HasVendorDbName() bool`

HasVendorDbName returns a boolean if a field has been set.

### GetLegalEntityType

`func (o *SecureVendorUpdateRequestDTO) GetLegalEntityType() string`

GetLegalEntityType returns the LegalEntityType field if non-nil, zero value otherwise.

### GetLegalEntityTypeOk

`func (o *SecureVendorUpdateRequestDTO) GetLegalEntityTypeOk() (*string, bool)`

GetLegalEntityTypeOk returns a tuple with the LegalEntityType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLegalEntityType

`func (o *SecureVendorUpdateRequestDTO) SetLegalEntityType(v string)`

SetLegalEntityType sets LegalEntityType field to given value.

### HasLegalEntityType

`func (o *SecureVendorUpdateRequestDTO) HasLegalEntityType() bool`

HasLegalEntityType returns a boolean if a field has been set.

### GetPaymentMethodType

`func (o *SecureVendorUpdateRequestDTO) GetPaymentMethodType() string`

GetPaymentMethodType returns the PaymentMethodType field if non-nil, zero value otherwise.

### GetPaymentMethodTypeOk

`func (o *SecureVendorUpdateRequestDTO) GetPaymentMethodTypeOk() (*string, bool)`

GetPaymentMethodTypeOk returns a tuple with the PaymentMethodType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentMethodType

`func (o *SecureVendorUpdateRequestDTO) SetPaymentMethodType(v string)`

SetPaymentMethodType sets PaymentMethodType field to given value.

### HasPaymentMethodType

`func (o *SecureVendorUpdateRequestDTO) HasPaymentMethodType() bool`

HasPaymentMethodType returns a boolean if a field has been set.

### GetNotificationType

`func (o *SecureVendorUpdateRequestDTO) GetNotificationType() string`

GetNotificationType returns the NotificationType field if non-nil, zero value otherwise.

### GetNotificationTypeOk

`func (o *SecureVendorUpdateRequestDTO) GetNotificationTypeOk() (*string, bool)`

GetNotificationTypeOk returns a tuple with the NotificationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNotificationType

`func (o *SecureVendorUpdateRequestDTO) SetNotificationType(v string)`

SetNotificationType sets NotificationType field to given value.

### HasNotificationType

`func (o *SecureVendorUpdateRequestDTO) HasNotificationType() bool`

HasNotificationType returns a boolean if a field has been set.

### GetVendorNotes

`func (o *SecureVendorUpdateRequestDTO) GetVendorNotes() string`

GetVendorNotes returns the VendorNotes field if non-nil, zero value otherwise.

### GetVendorNotesOk

`func (o *SecureVendorUpdateRequestDTO) GetVendorNotesOk() (*string, bool)`

GetVendorNotesOk returns a tuple with the VendorNotes field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVendorNotes

`func (o *SecureVendorUpdateRequestDTO) SetVendorNotes(v string)`

SetVendorNotes sets VendorNotes field to given value.

### HasVendorNotes

`func (o *SecureVendorUpdateRequestDTO) HasVendorNotes() bool`

HasVendorNotes returns a boolean if a field has been set.

### GetPhoneNumber

`func (o *SecureVendorUpdateRequestDTO) GetPhoneNumber() string`

GetPhoneNumber returns the PhoneNumber field if non-nil, zero value otherwise.

### GetPhoneNumberOk

`func (o *SecureVendorUpdateRequestDTO) GetPhoneNumberOk() (*string, bool)`

GetPhoneNumberOk returns a tuple with the PhoneNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhoneNumber

`func (o *SecureVendorUpdateRequestDTO) SetPhoneNumber(v string)`

SetPhoneNumber sets PhoneNumber field to given value.

### HasPhoneNumber

`func (o *SecureVendorUpdateRequestDTO) HasPhoneNumber() bool`

HasPhoneNumber returns a boolean if a field has been set.

### GetIsMobileNumber

`func (o *SecureVendorUpdateRequestDTO) GetIsMobileNumber() bool`

GetIsMobileNumber returns the IsMobileNumber field if non-nil, zero value otherwise.

### GetIsMobileNumberOk

`func (o *SecureVendorUpdateRequestDTO) GetIsMobileNumberOk() (*bool, bool)`

GetIsMobileNumberOk returns a tuple with the IsMobileNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsMobileNumber

`func (o *SecureVendorUpdateRequestDTO) SetIsMobileNumber(v bool)`

SetIsMobileNumber sets IsMobileNumber field to given value.

### HasIsMobileNumber

`func (o *SecureVendorUpdateRequestDTO) HasIsMobileNumber() bool`

HasIsMobileNumber returns a boolean if a field has been set.

### GetUseSameAsPhysicalAddress

`func (o *SecureVendorUpdateRequestDTO) GetUseSameAsPhysicalAddress() bool`

GetUseSameAsPhysicalAddress returns the UseSameAsPhysicalAddress field if non-nil, zero value otherwise.

### GetUseSameAsPhysicalAddressOk

`func (o *SecureVendorUpdateRequestDTO) GetUseSameAsPhysicalAddressOk() (*bool, bool)`

GetUseSameAsPhysicalAddressOk returns a tuple with the UseSameAsPhysicalAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUseSameAsPhysicalAddress

`func (o *SecureVendorUpdateRequestDTO) SetUseSameAsPhysicalAddress(v bool)`

SetUseSameAsPhysicalAddress sets UseSameAsPhysicalAddress field to given value.

### HasUseSameAsPhysicalAddress

`func (o *SecureVendorUpdateRequestDTO) HasUseSameAsPhysicalAddress() bool`

HasUseSameAsPhysicalAddress returns a boolean if a field has been set.

### GetEmail

`func (o *SecureVendorUpdateRequestDTO) GetEmail() string`

GetEmail returns the Email field if non-nil, zero value otherwise.

### GetEmailOk

`func (o *SecureVendorUpdateRequestDTO) GetEmailOk() (*string, bool)`

GetEmailOk returns a tuple with the Email field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmail

`func (o *SecureVendorUpdateRequestDTO) SetEmail(v string)`

SetEmail sets Email field to given value.

### HasEmail

`func (o *SecureVendorUpdateRequestDTO) HasEmail() bool`

HasEmail returns a boolean if a field has been set.

### GetUrl

`func (o *SecureVendorUpdateRequestDTO) GetUrl() string`

GetUrl returns the Url field if non-nil, zero value otherwise.

### GetUrlOk

`func (o *SecureVendorUpdateRequestDTO) GetUrlOk() (*string, bool)`

GetUrlOk returns a tuple with the Url field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUrl

`func (o *SecureVendorUpdateRequestDTO) SetUrl(v string)`

SetUrl sets Url field to given value.

### HasUrl

`func (o *SecureVendorUpdateRequestDTO) HasUrl() bool`

HasUrl returns a boolean if a field has been set.

### GetRemittanceAddress

`func (o *SecureVendorUpdateRequestDTO) GetRemittanceAddress() SecureVendorUpdateRequestDTORemittanceAddress`

GetRemittanceAddress returns the RemittanceAddress field if non-nil, zero value otherwise.

### GetRemittanceAddressOk

`func (o *SecureVendorUpdateRequestDTO) GetRemittanceAddressOk() (*SecureVendorUpdateRequestDTORemittanceAddress, bool)`

GetRemittanceAddressOk returns a tuple with the RemittanceAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemittanceAddress

`func (o *SecureVendorUpdateRequestDTO) SetRemittanceAddress(v SecureVendorUpdateRequestDTORemittanceAddress)`

SetRemittanceAddress sets RemittanceAddress field to given value.

### HasRemittanceAddress

`func (o *SecureVendorUpdateRequestDTO) HasRemittanceAddress() bool`

HasRemittanceAddress returns a boolean if a field has been set.

### GetPhysicalAddress

`func (o *SecureVendorUpdateRequestDTO) GetPhysicalAddress() SecureVendorUpdateRequestDTORemittanceAddress`

GetPhysicalAddress returns the PhysicalAddress field if non-nil, zero value otherwise.

### GetPhysicalAddressOk

`func (o *SecureVendorUpdateRequestDTO) GetPhysicalAddressOk() (*SecureVendorUpdateRequestDTORemittanceAddress, bool)`

GetPhysicalAddressOk returns a tuple with the PhysicalAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhysicalAddress

`func (o *SecureVendorUpdateRequestDTO) SetPhysicalAddress(v SecureVendorUpdateRequestDTORemittanceAddress)`

SetPhysicalAddress sets PhysicalAddress field to given value.

### HasPhysicalAddress

`func (o *SecureVendorUpdateRequestDTO) HasPhysicalAddress() bool`

HasPhysicalAddress returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



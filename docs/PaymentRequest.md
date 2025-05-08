# PaymentRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Token** | Pointer to **string** |  | [optional] 
**Type** | **string** |  | 
**TransactionCode** | **string** |  | 
**BillingContact** | Pointer to [**TransactionPaymentResponseBillingContact**](TransactionPaymentResponseBillingContact.md) |  | [optional] 
**PhoneCountryCode** | Pointer to **string** |  | [optional] 
**ChannelType** | **string** |  | 
**ProcessMethod** | Pointer to **string** |  | [optional] 
**TenderInfo** | [**PaymentRequestTenderInfo**](PaymentRequestTenderInfo.md) |  | 
**InvoiceNo** | Pointer to **string** |  | [optional] 
**ReferenceNo** | Pointer to **string** |  | [optional] 
**PaymentReference** | Pointer to **string** |  | [optional] 
**Remarks** | Pointer to **string** |  | [optional] 
**SaveCustomer** | Pointer to **bool** |  | [optional] 
**CaptchaToken** | Pointer to **string** |  | [optional] 
**ActionName** | Pointer to **string** |  | [optional] 
**AdditionalFields** | Pointer to **map[string]string** |  | [optional] 
**Issuer** | Pointer to **string** |  | [optional] 
**Splits** | Pointer to [**[]PaymentIntentRequestSplitsInner**](PaymentIntentRequestSplitsInner.md) |  | [optional] 
**OperationType** | Pointer to **string** |  | [optional] 
**SuppressTechnologyFee** | Pointer to **bool** |  | [optional] 
**OverrideTechnologyFee** | Pointer to **float32** |  | [optional] 
**IsPremiumFinancier** | Pointer to **bool** |  | [optional] 
**Pfr** | Pointer to [**PaymentIntentRequestPfr**](PaymentIntentRequestPfr.md) |  | [optional] 

## Methods

### NewPaymentRequest

`func NewPaymentRequest(type_ string, transactionCode string, channelType string, tenderInfo PaymentRequestTenderInfo, ) *PaymentRequest`

NewPaymentRequest instantiates a new PaymentRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPaymentRequestWithDefaults

`func NewPaymentRequestWithDefaults() *PaymentRequest`

NewPaymentRequestWithDefaults instantiates a new PaymentRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetToken

`func (o *PaymentRequest) GetToken() string`

GetToken returns the Token field if non-nil, zero value otherwise.

### GetTokenOk

`func (o *PaymentRequest) GetTokenOk() (*string, bool)`

GetTokenOk returns a tuple with the Token field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetToken

`func (o *PaymentRequest) SetToken(v string)`

SetToken sets Token field to given value.

### HasToken

`func (o *PaymentRequest) HasToken() bool`

HasToken returns a boolean if a field has been set.

### GetType

`func (o *PaymentRequest) GetType() string`

GetType returns the Type field if non-nil, zero value otherwise.

### GetTypeOk

`func (o *PaymentRequest) GetTypeOk() (*string, bool)`

GetTypeOk returns a tuple with the Type field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetType

`func (o *PaymentRequest) SetType(v string)`

SetType sets Type field to given value.


### GetTransactionCode

`func (o *PaymentRequest) GetTransactionCode() string`

GetTransactionCode returns the TransactionCode field if non-nil, zero value otherwise.

### GetTransactionCodeOk

`func (o *PaymentRequest) GetTransactionCodeOk() (*string, bool)`

GetTransactionCodeOk returns a tuple with the TransactionCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionCode

`func (o *PaymentRequest) SetTransactionCode(v string)`

SetTransactionCode sets TransactionCode field to given value.


### GetBillingContact

`func (o *PaymentRequest) GetBillingContact() TransactionPaymentResponseBillingContact`

GetBillingContact returns the BillingContact field if non-nil, zero value otherwise.

### GetBillingContactOk

`func (o *PaymentRequest) GetBillingContactOk() (*TransactionPaymentResponseBillingContact, bool)`

GetBillingContactOk returns a tuple with the BillingContact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBillingContact

`func (o *PaymentRequest) SetBillingContact(v TransactionPaymentResponseBillingContact)`

SetBillingContact sets BillingContact field to given value.

### HasBillingContact

`func (o *PaymentRequest) HasBillingContact() bool`

HasBillingContact returns a boolean if a field has been set.

### GetPhoneCountryCode

`func (o *PaymentRequest) GetPhoneCountryCode() string`

GetPhoneCountryCode returns the PhoneCountryCode field if non-nil, zero value otherwise.

### GetPhoneCountryCodeOk

`func (o *PaymentRequest) GetPhoneCountryCodeOk() (*string, bool)`

GetPhoneCountryCodeOk returns a tuple with the PhoneCountryCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPhoneCountryCode

`func (o *PaymentRequest) SetPhoneCountryCode(v string)`

SetPhoneCountryCode sets PhoneCountryCode field to given value.

### HasPhoneCountryCode

`func (o *PaymentRequest) HasPhoneCountryCode() bool`

HasPhoneCountryCode returns a boolean if a field has been set.

### GetChannelType

`func (o *PaymentRequest) GetChannelType() string`

GetChannelType returns the ChannelType field if non-nil, zero value otherwise.

### GetChannelTypeOk

`func (o *PaymentRequest) GetChannelTypeOk() (*string, bool)`

GetChannelTypeOk returns a tuple with the ChannelType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelType

`func (o *PaymentRequest) SetChannelType(v string)`

SetChannelType sets ChannelType field to given value.


### GetProcessMethod

`func (o *PaymentRequest) GetProcessMethod() string`

GetProcessMethod returns the ProcessMethod field if non-nil, zero value otherwise.

### GetProcessMethodOk

`func (o *PaymentRequest) GetProcessMethodOk() (*string, bool)`

GetProcessMethodOk returns a tuple with the ProcessMethod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessMethod

`func (o *PaymentRequest) SetProcessMethod(v string)`

SetProcessMethod sets ProcessMethod field to given value.

### HasProcessMethod

`func (o *PaymentRequest) HasProcessMethod() bool`

HasProcessMethod returns a boolean if a field has been set.

### GetTenderInfo

`func (o *PaymentRequest) GetTenderInfo() PaymentRequestTenderInfo`

GetTenderInfo returns the TenderInfo field if non-nil, zero value otherwise.

### GetTenderInfoOk

`func (o *PaymentRequest) GetTenderInfoOk() (*PaymentRequestTenderInfo, bool)`

GetTenderInfoOk returns a tuple with the TenderInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenderInfo

`func (o *PaymentRequest) SetTenderInfo(v PaymentRequestTenderInfo)`

SetTenderInfo sets TenderInfo field to given value.


### GetInvoiceNo

`func (o *PaymentRequest) GetInvoiceNo() string`

GetInvoiceNo returns the InvoiceNo field if non-nil, zero value otherwise.

### GetInvoiceNoOk

`func (o *PaymentRequest) GetInvoiceNoOk() (*string, bool)`

GetInvoiceNoOk returns a tuple with the InvoiceNo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvoiceNo

`func (o *PaymentRequest) SetInvoiceNo(v string)`

SetInvoiceNo sets InvoiceNo field to given value.

### HasInvoiceNo

`func (o *PaymentRequest) HasInvoiceNo() bool`

HasInvoiceNo returns a boolean if a field has been set.

### GetReferenceNo

`func (o *PaymentRequest) GetReferenceNo() string`

GetReferenceNo returns the ReferenceNo field if non-nil, zero value otherwise.

### GetReferenceNoOk

`func (o *PaymentRequest) GetReferenceNoOk() (*string, bool)`

GetReferenceNoOk returns a tuple with the ReferenceNo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferenceNo

`func (o *PaymentRequest) SetReferenceNo(v string)`

SetReferenceNo sets ReferenceNo field to given value.

### HasReferenceNo

`func (o *PaymentRequest) HasReferenceNo() bool`

HasReferenceNo returns a boolean if a field has been set.

### GetPaymentReference

`func (o *PaymentRequest) GetPaymentReference() string`

GetPaymentReference returns the PaymentReference field if non-nil, zero value otherwise.

### GetPaymentReferenceOk

`func (o *PaymentRequest) GetPaymentReferenceOk() (*string, bool)`

GetPaymentReferenceOk returns a tuple with the PaymentReference field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentReference

`func (o *PaymentRequest) SetPaymentReference(v string)`

SetPaymentReference sets PaymentReference field to given value.

### HasPaymentReference

`func (o *PaymentRequest) HasPaymentReference() bool`

HasPaymentReference returns a boolean if a field has been set.

### GetRemarks

`func (o *PaymentRequest) GetRemarks() string`

GetRemarks returns the Remarks field if non-nil, zero value otherwise.

### GetRemarksOk

`func (o *PaymentRequest) GetRemarksOk() (*string, bool)`

GetRemarksOk returns a tuple with the Remarks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemarks

`func (o *PaymentRequest) SetRemarks(v string)`

SetRemarks sets Remarks field to given value.

### HasRemarks

`func (o *PaymentRequest) HasRemarks() bool`

HasRemarks returns a boolean if a field has been set.

### GetSaveCustomer

`func (o *PaymentRequest) GetSaveCustomer() bool`

GetSaveCustomer returns the SaveCustomer field if non-nil, zero value otherwise.

### GetSaveCustomerOk

`func (o *PaymentRequest) GetSaveCustomerOk() (*bool, bool)`

GetSaveCustomerOk returns a tuple with the SaveCustomer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSaveCustomer

`func (o *PaymentRequest) SetSaveCustomer(v bool)`

SetSaveCustomer sets SaveCustomer field to given value.

### HasSaveCustomer

`func (o *PaymentRequest) HasSaveCustomer() bool`

HasSaveCustomer returns a boolean if a field has been set.

### GetCaptchaToken

`func (o *PaymentRequest) GetCaptchaToken() string`

GetCaptchaToken returns the CaptchaToken field if non-nil, zero value otherwise.

### GetCaptchaTokenOk

`func (o *PaymentRequest) GetCaptchaTokenOk() (*string, bool)`

GetCaptchaTokenOk returns a tuple with the CaptchaToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCaptchaToken

`func (o *PaymentRequest) SetCaptchaToken(v string)`

SetCaptchaToken sets CaptchaToken field to given value.

### HasCaptchaToken

`func (o *PaymentRequest) HasCaptchaToken() bool`

HasCaptchaToken returns a boolean if a field has been set.

### GetActionName

`func (o *PaymentRequest) GetActionName() string`

GetActionName returns the ActionName field if non-nil, zero value otherwise.

### GetActionNameOk

`func (o *PaymentRequest) GetActionNameOk() (*string, bool)`

GetActionNameOk returns a tuple with the ActionName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetActionName

`func (o *PaymentRequest) SetActionName(v string)`

SetActionName sets ActionName field to given value.

### HasActionName

`func (o *PaymentRequest) HasActionName() bool`

HasActionName returns a boolean if a field has been set.

### GetAdditionalFields

`func (o *PaymentRequest) GetAdditionalFields() map[string]string`

GetAdditionalFields returns the AdditionalFields field if non-nil, zero value otherwise.

### GetAdditionalFieldsOk

`func (o *PaymentRequest) GetAdditionalFieldsOk() (*map[string]string, bool)`

GetAdditionalFieldsOk returns a tuple with the AdditionalFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdditionalFields

`func (o *PaymentRequest) SetAdditionalFields(v map[string]string)`

SetAdditionalFields sets AdditionalFields field to given value.

### HasAdditionalFields

`func (o *PaymentRequest) HasAdditionalFields() bool`

HasAdditionalFields returns a boolean if a field has been set.

### GetIssuer

`func (o *PaymentRequest) GetIssuer() string`

GetIssuer returns the Issuer field if non-nil, zero value otherwise.

### GetIssuerOk

`func (o *PaymentRequest) GetIssuerOk() (*string, bool)`

GetIssuerOk returns a tuple with the Issuer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIssuer

`func (o *PaymentRequest) SetIssuer(v string)`

SetIssuer sets Issuer field to given value.

### HasIssuer

`func (o *PaymentRequest) HasIssuer() bool`

HasIssuer returns a boolean if a field has been set.

### GetSplits

`func (o *PaymentRequest) GetSplits() []PaymentIntentRequestSplitsInner`

GetSplits returns the Splits field if non-nil, zero value otherwise.

### GetSplitsOk

`func (o *PaymentRequest) GetSplitsOk() (*[]PaymentIntentRequestSplitsInner, bool)`

GetSplitsOk returns a tuple with the Splits field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSplits

`func (o *PaymentRequest) SetSplits(v []PaymentIntentRequestSplitsInner)`

SetSplits sets Splits field to given value.

### HasSplits

`func (o *PaymentRequest) HasSplits() bool`

HasSplits returns a boolean if a field has been set.

### GetOperationType

`func (o *PaymentRequest) GetOperationType() string`

GetOperationType returns the OperationType field if non-nil, zero value otherwise.

### GetOperationTypeOk

`func (o *PaymentRequest) GetOperationTypeOk() (*string, bool)`

GetOperationTypeOk returns a tuple with the OperationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperationType

`func (o *PaymentRequest) SetOperationType(v string)`

SetOperationType sets OperationType field to given value.

### HasOperationType

`func (o *PaymentRequest) HasOperationType() bool`

HasOperationType returns a boolean if a field has been set.

### GetSuppressTechnologyFee

`func (o *PaymentRequest) GetSuppressTechnologyFee() bool`

GetSuppressTechnologyFee returns the SuppressTechnologyFee field if non-nil, zero value otherwise.

### GetSuppressTechnologyFeeOk

`func (o *PaymentRequest) GetSuppressTechnologyFeeOk() (*bool, bool)`

GetSuppressTechnologyFeeOk returns a tuple with the SuppressTechnologyFee field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuppressTechnologyFee

`func (o *PaymentRequest) SetSuppressTechnologyFee(v bool)`

SetSuppressTechnologyFee sets SuppressTechnologyFee field to given value.

### HasSuppressTechnologyFee

`func (o *PaymentRequest) HasSuppressTechnologyFee() bool`

HasSuppressTechnologyFee returns a boolean if a field has been set.

### GetOverrideTechnologyFee

`func (o *PaymentRequest) GetOverrideTechnologyFee() float32`

GetOverrideTechnologyFee returns the OverrideTechnologyFee field if non-nil, zero value otherwise.

### GetOverrideTechnologyFeeOk

`func (o *PaymentRequest) GetOverrideTechnologyFeeOk() (*float32, bool)`

GetOverrideTechnologyFeeOk returns a tuple with the OverrideTechnologyFee field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOverrideTechnologyFee

`func (o *PaymentRequest) SetOverrideTechnologyFee(v float32)`

SetOverrideTechnologyFee sets OverrideTechnologyFee field to given value.

### HasOverrideTechnologyFee

`func (o *PaymentRequest) HasOverrideTechnologyFee() bool`

HasOverrideTechnologyFee returns a boolean if a field has been set.

### GetIsPremiumFinancier

`func (o *PaymentRequest) GetIsPremiumFinancier() bool`

GetIsPremiumFinancier returns the IsPremiumFinancier field if non-nil, zero value otherwise.

### GetIsPremiumFinancierOk

`func (o *PaymentRequest) GetIsPremiumFinancierOk() (*bool, bool)`

GetIsPremiumFinancierOk returns a tuple with the IsPremiumFinancier field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsPremiumFinancier

`func (o *PaymentRequest) SetIsPremiumFinancier(v bool)`

SetIsPremiumFinancier sets IsPremiumFinancier field to given value.

### HasIsPremiumFinancier

`func (o *PaymentRequest) HasIsPremiumFinancier() bool`

HasIsPremiumFinancier returns a boolean if a field has been set.

### GetPfr

`func (o *PaymentRequest) GetPfr() PaymentIntentRequestPfr`

GetPfr returns the Pfr field if non-nil, zero value otherwise.

### GetPfrOk

`func (o *PaymentRequest) GetPfrOk() (*PaymentIntentRequestPfr, bool)`

GetPfrOk returns a tuple with the Pfr field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPfr

`func (o *PaymentRequest) SetPfr(v PaymentIntentRequestPfr)`

SetPfr sets Pfr field to given value.

### HasPfr

`func (o *PaymentRequest) HasPfr() bool`

HasPfr returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



# SecureTransactionDetailDTO

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TransactionId** | Pointer to **string** |  | [optional] 
**TraceNumber** | Pointer to **string** |  | [optional] 
**TransactionCode** | Pointer to **string** |  | [optional] 
**TransactionOrigin** | Pointer to **string** |  | [optional] 
**RefundOrigin** | Pointer to [**TransactionPaymentResponseRefundOrigin**](TransactionPaymentResponseRefundOrigin.md) |  | [optional] 
**BillingContact** | Pointer to [**TransactionPaymentResponseBillingContact**](TransactionPaymentResponseBillingContact.md) |  | [optional] 
**ShippingContact** | Pointer to [**TransactionPaymentResponseBillingContact**](TransactionPaymentResponseBillingContact.md) |  | [optional] 
**ReferenceTransactionId** | Pointer to **string** |  | [optional] 
**TransactionDate** | Pointer to **string** |  | [optional] 
**MerchantId** | Pointer to **string** |  | [optional] 
**IpAddress** | Pointer to **string** |  | [optional] 
**OperationType** | Pointer to **string** |  | [optional] 
**ChannelType** | Pointer to **string** |  | [optional] 
**ProcessMethod** | Pointer to **string** |  | [optional] 
**ProcessorName** | Pointer to **string** |  | [optional] 
**IsDebit** | Pointer to **bool** |  | [optional] 
**TenderInfo** | Pointer to [**SecureTransactionDetailDTOTenderInfo**](SecureTransactionDetailDTOTenderInfo.md) |  | [optional] 
**ReferenceCustomerId** | Pointer to **string** |  | [optional] 
**InvoiceNo** | Pointer to **string** |  | [optional] 
**ReferenceNo** | Pointer to **string** |  | [optional] 
**Remarks** | Pointer to **string** |  | [optional] 
**RecurringType** | Pointer to **string** |  | [optional] 
**RecurringId** | Pointer to **string** |  | [optional] 
**InstallmentNumber** | Pointer to **float32** |  | [optional] 
**InstallmentCount** | Pointer to **float32** |  | [optional] 
**AllowDuplicates** | Pointer to **bool** |  | [optional] 
**VerificationEnabled** | Pointer to **bool** |  | [optional] 
**SentSuccessNotification** | Pointer to **bool** |  | [optional] 
**SentFailedNotification** | Pointer to **bool** |  | [optional] 
**TrainingMode** | Pointer to **bool** |  | [optional] 
**TerminalId** | Pointer to **string** |  | [optional] 
**IsOffline** | Pointer to **bool** |  | [optional] 
**TransactionStatus** | Pointer to **string** |  | [optional] 
**PreviousTransactionStatus** | Pointer to **string** |  | [optional] 
**TransactionResult** | Pointer to [**TransactionPaymentResponseTransactionResult**](TransactionPaymentResponseTransactionResult.md) |  | [optional] 
**Level** | Pointer to **float32** |  | [optional] 
**PartnerId** | Pointer to **string** |  | [optional] 
**OrderId** | Pointer to **string** |  | [optional] 
**InvoiceId** | Pointer to **string** |  | [optional] 
**PaymentLinkId** | Pointer to **string** |  | [optional] 
**AdditionalFields** | Pointer to **string** |  | [optional] 
**SettlementDate** | Pointer to **string** |  | [optional] 
**Issuer** | Pointer to **string** |  | [optional] 
**PaymentReference** | Pointer to **string** |  | [optional] 
**RefundReference** | Pointer to **string** |  | [optional] 

## Methods

### NewSecureTransactionDetailDTO

`func NewSecureTransactionDetailDTO() *SecureTransactionDetailDTO`

NewSecureTransactionDetailDTO instantiates a new SecureTransactionDetailDTO object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewSecureTransactionDetailDTOWithDefaults

`func NewSecureTransactionDetailDTOWithDefaults() *SecureTransactionDetailDTO`

NewSecureTransactionDetailDTOWithDefaults instantiates a new SecureTransactionDetailDTO object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTransactionId

`func (o *SecureTransactionDetailDTO) GetTransactionId() string`

GetTransactionId returns the TransactionId field if non-nil, zero value otherwise.

### GetTransactionIdOk

`func (o *SecureTransactionDetailDTO) GetTransactionIdOk() (*string, bool)`

GetTransactionIdOk returns a tuple with the TransactionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionId

`func (o *SecureTransactionDetailDTO) SetTransactionId(v string)`

SetTransactionId sets TransactionId field to given value.

### HasTransactionId

`func (o *SecureTransactionDetailDTO) HasTransactionId() bool`

HasTransactionId returns a boolean if a field has been set.

### GetTraceNumber

`func (o *SecureTransactionDetailDTO) GetTraceNumber() string`

GetTraceNumber returns the TraceNumber field if non-nil, zero value otherwise.

### GetTraceNumberOk

`func (o *SecureTransactionDetailDTO) GetTraceNumberOk() (*string, bool)`

GetTraceNumberOk returns a tuple with the TraceNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTraceNumber

`func (o *SecureTransactionDetailDTO) SetTraceNumber(v string)`

SetTraceNumber sets TraceNumber field to given value.

### HasTraceNumber

`func (o *SecureTransactionDetailDTO) HasTraceNumber() bool`

HasTraceNumber returns a boolean if a field has been set.

### GetTransactionCode

`func (o *SecureTransactionDetailDTO) GetTransactionCode() string`

GetTransactionCode returns the TransactionCode field if non-nil, zero value otherwise.

### GetTransactionCodeOk

`func (o *SecureTransactionDetailDTO) GetTransactionCodeOk() (*string, bool)`

GetTransactionCodeOk returns a tuple with the TransactionCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionCode

`func (o *SecureTransactionDetailDTO) SetTransactionCode(v string)`

SetTransactionCode sets TransactionCode field to given value.

### HasTransactionCode

`func (o *SecureTransactionDetailDTO) HasTransactionCode() bool`

HasTransactionCode returns a boolean if a field has been set.

### GetTransactionOrigin

`func (o *SecureTransactionDetailDTO) GetTransactionOrigin() string`

GetTransactionOrigin returns the TransactionOrigin field if non-nil, zero value otherwise.

### GetTransactionOriginOk

`func (o *SecureTransactionDetailDTO) GetTransactionOriginOk() (*string, bool)`

GetTransactionOriginOk returns a tuple with the TransactionOrigin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionOrigin

`func (o *SecureTransactionDetailDTO) SetTransactionOrigin(v string)`

SetTransactionOrigin sets TransactionOrigin field to given value.

### HasTransactionOrigin

`func (o *SecureTransactionDetailDTO) HasTransactionOrigin() bool`

HasTransactionOrigin returns a boolean if a field has been set.

### GetRefundOrigin

`func (o *SecureTransactionDetailDTO) GetRefundOrigin() TransactionPaymentResponseRefundOrigin`

GetRefundOrigin returns the RefundOrigin field if non-nil, zero value otherwise.

### GetRefundOriginOk

`func (o *SecureTransactionDetailDTO) GetRefundOriginOk() (*TransactionPaymentResponseRefundOrigin, bool)`

GetRefundOriginOk returns a tuple with the RefundOrigin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefundOrigin

`func (o *SecureTransactionDetailDTO) SetRefundOrigin(v TransactionPaymentResponseRefundOrigin)`

SetRefundOrigin sets RefundOrigin field to given value.

### HasRefundOrigin

`func (o *SecureTransactionDetailDTO) HasRefundOrigin() bool`

HasRefundOrigin returns a boolean if a field has been set.

### GetBillingContact

`func (o *SecureTransactionDetailDTO) GetBillingContact() TransactionPaymentResponseBillingContact`

GetBillingContact returns the BillingContact field if non-nil, zero value otherwise.

### GetBillingContactOk

`func (o *SecureTransactionDetailDTO) GetBillingContactOk() (*TransactionPaymentResponseBillingContact, bool)`

GetBillingContactOk returns a tuple with the BillingContact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBillingContact

`func (o *SecureTransactionDetailDTO) SetBillingContact(v TransactionPaymentResponseBillingContact)`

SetBillingContact sets BillingContact field to given value.

### HasBillingContact

`func (o *SecureTransactionDetailDTO) HasBillingContact() bool`

HasBillingContact returns a boolean if a field has been set.

### GetShippingContact

`func (o *SecureTransactionDetailDTO) GetShippingContact() TransactionPaymentResponseBillingContact`

GetShippingContact returns the ShippingContact field if non-nil, zero value otherwise.

### GetShippingContactOk

`func (o *SecureTransactionDetailDTO) GetShippingContactOk() (*TransactionPaymentResponseBillingContact, bool)`

GetShippingContactOk returns a tuple with the ShippingContact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetShippingContact

`func (o *SecureTransactionDetailDTO) SetShippingContact(v TransactionPaymentResponseBillingContact)`

SetShippingContact sets ShippingContact field to given value.

### HasShippingContact

`func (o *SecureTransactionDetailDTO) HasShippingContact() bool`

HasShippingContact returns a boolean if a field has been set.

### GetReferenceTransactionId

`func (o *SecureTransactionDetailDTO) GetReferenceTransactionId() string`

GetReferenceTransactionId returns the ReferenceTransactionId field if non-nil, zero value otherwise.

### GetReferenceTransactionIdOk

`func (o *SecureTransactionDetailDTO) GetReferenceTransactionIdOk() (*string, bool)`

GetReferenceTransactionIdOk returns a tuple with the ReferenceTransactionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferenceTransactionId

`func (o *SecureTransactionDetailDTO) SetReferenceTransactionId(v string)`

SetReferenceTransactionId sets ReferenceTransactionId field to given value.

### HasReferenceTransactionId

`func (o *SecureTransactionDetailDTO) HasReferenceTransactionId() bool`

HasReferenceTransactionId returns a boolean if a field has been set.

### GetTransactionDate

`func (o *SecureTransactionDetailDTO) GetTransactionDate() string`

GetTransactionDate returns the TransactionDate field if non-nil, zero value otherwise.

### GetTransactionDateOk

`func (o *SecureTransactionDetailDTO) GetTransactionDateOk() (*string, bool)`

GetTransactionDateOk returns a tuple with the TransactionDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionDate

`func (o *SecureTransactionDetailDTO) SetTransactionDate(v string)`

SetTransactionDate sets TransactionDate field to given value.

### HasTransactionDate

`func (o *SecureTransactionDetailDTO) HasTransactionDate() bool`

HasTransactionDate returns a boolean if a field has been set.

### GetMerchantId

`func (o *SecureTransactionDetailDTO) GetMerchantId() string`

GetMerchantId returns the MerchantId field if non-nil, zero value otherwise.

### GetMerchantIdOk

`func (o *SecureTransactionDetailDTO) GetMerchantIdOk() (*string, bool)`

GetMerchantIdOk returns a tuple with the MerchantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMerchantId

`func (o *SecureTransactionDetailDTO) SetMerchantId(v string)`

SetMerchantId sets MerchantId field to given value.

### HasMerchantId

`func (o *SecureTransactionDetailDTO) HasMerchantId() bool`

HasMerchantId returns a boolean if a field has been set.

### GetIpAddress

`func (o *SecureTransactionDetailDTO) GetIpAddress() string`

GetIpAddress returns the IpAddress field if non-nil, zero value otherwise.

### GetIpAddressOk

`func (o *SecureTransactionDetailDTO) GetIpAddressOk() (*string, bool)`

GetIpAddressOk returns a tuple with the IpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddress

`func (o *SecureTransactionDetailDTO) SetIpAddress(v string)`

SetIpAddress sets IpAddress field to given value.

### HasIpAddress

`func (o *SecureTransactionDetailDTO) HasIpAddress() bool`

HasIpAddress returns a boolean if a field has been set.

### GetOperationType

`func (o *SecureTransactionDetailDTO) GetOperationType() string`

GetOperationType returns the OperationType field if non-nil, zero value otherwise.

### GetOperationTypeOk

`func (o *SecureTransactionDetailDTO) GetOperationTypeOk() (*string, bool)`

GetOperationTypeOk returns a tuple with the OperationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperationType

`func (o *SecureTransactionDetailDTO) SetOperationType(v string)`

SetOperationType sets OperationType field to given value.

### HasOperationType

`func (o *SecureTransactionDetailDTO) HasOperationType() bool`

HasOperationType returns a boolean if a field has been set.

### GetChannelType

`func (o *SecureTransactionDetailDTO) GetChannelType() string`

GetChannelType returns the ChannelType field if non-nil, zero value otherwise.

### GetChannelTypeOk

`func (o *SecureTransactionDetailDTO) GetChannelTypeOk() (*string, bool)`

GetChannelTypeOk returns a tuple with the ChannelType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelType

`func (o *SecureTransactionDetailDTO) SetChannelType(v string)`

SetChannelType sets ChannelType field to given value.

### HasChannelType

`func (o *SecureTransactionDetailDTO) HasChannelType() bool`

HasChannelType returns a boolean if a field has been set.

### GetProcessMethod

`func (o *SecureTransactionDetailDTO) GetProcessMethod() string`

GetProcessMethod returns the ProcessMethod field if non-nil, zero value otherwise.

### GetProcessMethodOk

`func (o *SecureTransactionDetailDTO) GetProcessMethodOk() (*string, bool)`

GetProcessMethodOk returns a tuple with the ProcessMethod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessMethod

`func (o *SecureTransactionDetailDTO) SetProcessMethod(v string)`

SetProcessMethod sets ProcessMethod field to given value.

### HasProcessMethod

`func (o *SecureTransactionDetailDTO) HasProcessMethod() bool`

HasProcessMethod returns a boolean if a field has been set.

### GetProcessorName

`func (o *SecureTransactionDetailDTO) GetProcessorName() string`

GetProcessorName returns the ProcessorName field if non-nil, zero value otherwise.

### GetProcessorNameOk

`func (o *SecureTransactionDetailDTO) GetProcessorNameOk() (*string, bool)`

GetProcessorNameOk returns a tuple with the ProcessorName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessorName

`func (o *SecureTransactionDetailDTO) SetProcessorName(v string)`

SetProcessorName sets ProcessorName field to given value.

### HasProcessorName

`func (o *SecureTransactionDetailDTO) HasProcessorName() bool`

HasProcessorName returns a boolean if a field has been set.

### GetIsDebit

`func (o *SecureTransactionDetailDTO) GetIsDebit() bool`

GetIsDebit returns the IsDebit field if non-nil, zero value otherwise.

### GetIsDebitOk

`func (o *SecureTransactionDetailDTO) GetIsDebitOk() (*bool, bool)`

GetIsDebitOk returns a tuple with the IsDebit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDebit

`func (o *SecureTransactionDetailDTO) SetIsDebit(v bool)`

SetIsDebit sets IsDebit field to given value.

### HasIsDebit

`func (o *SecureTransactionDetailDTO) HasIsDebit() bool`

HasIsDebit returns a boolean if a field has been set.

### GetTenderInfo

`func (o *SecureTransactionDetailDTO) GetTenderInfo() SecureTransactionDetailDTOTenderInfo`

GetTenderInfo returns the TenderInfo field if non-nil, zero value otherwise.

### GetTenderInfoOk

`func (o *SecureTransactionDetailDTO) GetTenderInfoOk() (*SecureTransactionDetailDTOTenderInfo, bool)`

GetTenderInfoOk returns a tuple with the TenderInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTenderInfo

`func (o *SecureTransactionDetailDTO) SetTenderInfo(v SecureTransactionDetailDTOTenderInfo)`

SetTenderInfo sets TenderInfo field to given value.

### HasTenderInfo

`func (o *SecureTransactionDetailDTO) HasTenderInfo() bool`

HasTenderInfo returns a boolean if a field has been set.

### GetReferenceCustomerId

`func (o *SecureTransactionDetailDTO) GetReferenceCustomerId() string`

GetReferenceCustomerId returns the ReferenceCustomerId field if non-nil, zero value otherwise.

### GetReferenceCustomerIdOk

`func (o *SecureTransactionDetailDTO) GetReferenceCustomerIdOk() (*string, bool)`

GetReferenceCustomerIdOk returns a tuple with the ReferenceCustomerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferenceCustomerId

`func (o *SecureTransactionDetailDTO) SetReferenceCustomerId(v string)`

SetReferenceCustomerId sets ReferenceCustomerId field to given value.

### HasReferenceCustomerId

`func (o *SecureTransactionDetailDTO) HasReferenceCustomerId() bool`

HasReferenceCustomerId returns a boolean if a field has been set.

### GetInvoiceNo

`func (o *SecureTransactionDetailDTO) GetInvoiceNo() string`

GetInvoiceNo returns the InvoiceNo field if non-nil, zero value otherwise.

### GetInvoiceNoOk

`func (o *SecureTransactionDetailDTO) GetInvoiceNoOk() (*string, bool)`

GetInvoiceNoOk returns a tuple with the InvoiceNo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvoiceNo

`func (o *SecureTransactionDetailDTO) SetInvoiceNo(v string)`

SetInvoiceNo sets InvoiceNo field to given value.

### HasInvoiceNo

`func (o *SecureTransactionDetailDTO) HasInvoiceNo() bool`

HasInvoiceNo returns a boolean if a field has been set.

### GetReferenceNo

`func (o *SecureTransactionDetailDTO) GetReferenceNo() string`

GetReferenceNo returns the ReferenceNo field if non-nil, zero value otherwise.

### GetReferenceNoOk

`func (o *SecureTransactionDetailDTO) GetReferenceNoOk() (*string, bool)`

GetReferenceNoOk returns a tuple with the ReferenceNo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferenceNo

`func (o *SecureTransactionDetailDTO) SetReferenceNo(v string)`

SetReferenceNo sets ReferenceNo field to given value.

### HasReferenceNo

`func (o *SecureTransactionDetailDTO) HasReferenceNo() bool`

HasReferenceNo returns a boolean if a field has been set.

### GetRemarks

`func (o *SecureTransactionDetailDTO) GetRemarks() string`

GetRemarks returns the Remarks field if non-nil, zero value otherwise.

### GetRemarksOk

`func (o *SecureTransactionDetailDTO) GetRemarksOk() (*string, bool)`

GetRemarksOk returns a tuple with the Remarks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemarks

`func (o *SecureTransactionDetailDTO) SetRemarks(v string)`

SetRemarks sets Remarks field to given value.

### HasRemarks

`func (o *SecureTransactionDetailDTO) HasRemarks() bool`

HasRemarks returns a boolean if a field has been set.

### GetRecurringType

`func (o *SecureTransactionDetailDTO) GetRecurringType() string`

GetRecurringType returns the RecurringType field if non-nil, zero value otherwise.

### GetRecurringTypeOk

`func (o *SecureTransactionDetailDTO) GetRecurringTypeOk() (*string, bool)`

GetRecurringTypeOk returns a tuple with the RecurringType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecurringType

`func (o *SecureTransactionDetailDTO) SetRecurringType(v string)`

SetRecurringType sets RecurringType field to given value.

### HasRecurringType

`func (o *SecureTransactionDetailDTO) HasRecurringType() bool`

HasRecurringType returns a boolean if a field has been set.

### GetRecurringId

`func (o *SecureTransactionDetailDTO) GetRecurringId() string`

GetRecurringId returns the RecurringId field if non-nil, zero value otherwise.

### GetRecurringIdOk

`func (o *SecureTransactionDetailDTO) GetRecurringIdOk() (*string, bool)`

GetRecurringIdOk returns a tuple with the RecurringId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecurringId

`func (o *SecureTransactionDetailDTO) SetRecurringId(v string)`

SetRecurringId sets RecurringId field to given value.

### HasRecurringId

`func (o *SecureTransactionDetailDTO) HasRecurringId() bool`

HasRecurringId returns a boolean if a field has been set.

### GetInstallmentNumber

`func (o *SecureTransactionDetailDTO) GetInstallmentNumber() float32`

GetInstallmentNumber returns the InstallmentNumber field if non-nil, zero value otherwise.

### GetInstallmentNumberOk

`func (o *SecureTransactionDetailDTO) GetInstallmentNumberOk() (*float32, bool)`

GetInstallmentNumberOk returns a tuple with the InstallmentNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInstallmentNumber

`func (o *SecureTransactionDetailDTO) SetInstallmentNumber(v float32)`

SetInstallmentNumber sets InstallmentNumber field to given value.

### HasInstallmentNumber

`func (o *SecureTransactionDetailDTO) HasInstallmentNumber() bool`

HasInstallmentNumber returns a boolean if a field has been set.

### GetInstallmentCount

`func (o *SecureTransactionDetailDTO) GetInstallmentCount() float32`

GetInstallmentCount returns the InstallmentCount field if non-nil, zero value otherwise.

### GetInstallmentCountOk

`func (o *SecureTransactionDetailDTO) GetInstallmentCountOk() (*float32, bool)`

GetInstallmentCountOk returns a tuple with the InstallmentCount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInstallmentCount

`func (o *SecureTransactionDetailDTO) SetInstallmentCount(v float32)`

SetInstallmentCount sets InstallmentCount field to given value.

### HasInstallmentCount

`func (o *SecureTransactionDetailDTO) HasInstallmentCount() bool`

HasInstallmentCount returns a boolean if a field has been set.

### GetAllowDuplicates

`func (o *SecureTransactionDetailDTO) GetAllowDuplicates() bool`

GetAllowDuplicates returns the AllowDuplicates field if non-nil, zero value otherwise.

### GetAllowDuplicatesOk

`func (o *SecureTransactionDetailDTO) GetAllowDuplicatesOk() (*bool, bool)`

GetAllowDuplicatesOk returns a tuple with the AllowDuplicates field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowDuplicates

`func (o *SecureTransactionDetailDTO) SetAllowDuplicates(v bool)`

SetAllowDuplicates sets AllowDuplicates field to given value.

### HasAllowDuplicates

`func (o *SecureTransactionDetailDTO) HasAllowDuplicates() bool`

HasAllowDuplicates returns a boolean if a field has been set.

### GetVerificationEnabled

`func (o *SecureTransactionDetailDTO) GetVerificationEnabled() bool`

GetVerificationEnabled returns the VerificationEnabled field if non-nil, zero value otherwise.

### GetVerificationEnabledOk

`func (o *SecureTransactionDetailDTO) GetVerificationEnabledOk() (*bool, bool)`

GetVerificationEnabledOk returns a tuple with the VerificationEnabled field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerificationEnabled

`func (o *SecureTransactionDetailDTO) SetVerificationEnabled(v bool)`

SetVerificationEnabled sets VerificationEnabled field to given value.

### HasVerificationEnabled

`func (o *SecureTransactionDetailDTO) HasVerificationEnabled() bool`

HasVerificationEnabled returns a boolean if a field has been set.

### GetSentSuccessNotification

`func (o *SecureTransactionDetailDTO) GetSentSuccessNotification() bool`

GetSentSuccessNotification returns the SentSuccessNotification field if non-nil, zero value otherwise.

### GetSentSuccessNotificationOk

`func (o *SecureTransactionDetailDTO) GetSentSuccessNotificationOk() (*bool, bool)`

GetSentSuccessNotificationOk returns a tuple with the SentSuccessNotification field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSentSuccessNotification

`func (o *SecureTransactionDetailDTO) SetSentSuccessNotification(v bool)`

SetSentSuccessNotification sets SentSuccessNotification field to given value.

### HasSentSuccessNotification

`func (o *SecureTransactionDetailDTO) HasSentSuccessNotification() bool`

HasSentSuccessNotification returns a boolean if a field has been set.

### GetSentFailedNotification

`func (o *SecureTransactionDetailDTO) GetSentFailedNotification() bool`

GetSentFailedNotification returns the SentFailedNotification field if non-nil, zero value otherwise.

### GetSentFailedNotificationOk

`func (o *SecureTransactionDetailDTO) GetSentFailedNotificationOk() (*bool, bool)`

GetSentFailedNotificationOk returns a tuple with the SentFailedNotification field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSentFailedNotification

`func (o *SecureTransactionDetailDTO) SetSentFailedNotification(v bool)`

SetSentFailedNotification sets SentFailedNotification field to given value.

### HasSentFailedNotification

`func (o *SecureTransactionDetailDTO) HasSentFailedNotification() bool`

HasSentFailedNotification returns a boolean if a field has been set.

### GetTrainingMode

`func (o *SecureTransactionDetailDTO) GetTrainingMode() bool`

GetTrainingMode returns the TrainingMode field if non-nil, zero value otherwise.

### GetTrainingModeOk

`func (o *SecureTransactionDetailDTO) GetTrainingModeOk() (*bool, bool)`

GetTrainingModeOk returns a tuple with the TrainingMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrainingMode

`func (o *SecureTransactionDetailDTO) SetTrainingMode(v bool)`

SetTrainingMode sets TrainingMode field to given value.

### HasTrainingMode

`func (o *SecureTransactionDetailDTO) HasTrainingMode() bool`

HasTrainingMode returns a boolean if a field has been set.

### GetTerminalId

`func (o *SecureTransactionDetailDTO) GetTerminalId() string`

GetTerminalId returns the TerminalId field if non-nil, zero value otherwise.

### GetTerminalIdOk

`func (o *SecureTransactionDetailDTO) GetTerminalIdOk() (*string, bool)`

GetTerminalIdOk returns a tuple with the TerminalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTerminalId

`func (o *SecureTransactionDetailDTO) SetTerminalId(v string)`

SetTerminalId sets TerminalId field to given value.

### HasTerminalId

`func (o *SecureTransactionDetailDTO) HasTerminalId() bool`

HasTerminalId returns a boolean if a field has been set.

### GetIsOffline

`func (o *SecureTransactionDetailDTO) GetIsOffline() bool`

GetIsOffline returns the IsOffline field if non-nil, zero value otherwise.

### GetIsOfflineOk

`func (o *SecureTransactionDetailDTO) GetIsOfflineOk() (*bool, bool)`

GetIsOfflineOk returns a tuple with the IsOffline field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsOffline

`func (o *SecureTransactionDetailDTO) SetIsOffline(v bool)`

SetIsOffline sets IsOffline field to given value.

### HasIsOffline

`func (o *SecureTransactionDetailDTO) HasIsOffline() bool`

HasIsOffline returns a boolean if a field has been set.

### GetTransactionStatus

`func (o *SecureTransactionDetailDTO) GetTransactionStatus() string`

GetTransactionStatus returns the TransactionStatus field if non-nil, zero value otherwise.

### GetTransactionStatusOk

`func (o *SecureTransactionDetailDTO) GetTransactionStatusOk() (*string, bool)`

GetTransactionStatusOk returns a tuple with the TransactionStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionStatus

`func (o *SecureTransactionDetailDTO) SetTransactionStatus(v string)`

SetTransactionStatus sets TransactionStatus field to given value.

### HasTransactionStatus

`func (o *SecureTransactionDetailDTO) HasTransactionStatus() bool`

HasTransactionStatus returns a boolean if a field has been set.

### GetPreviousTransactionStatus

`func (o *SecureTransactionDetailDTO) GetPreviousTransactionStatus() string`

GetPreviousTransactionStatus returns the PreviousTransactionStatus field if non-nil, zero value otherwise.

### GetPreviousTransactionStatusOk

`func (o *SecureTransactionDetailDTO) GetPreviousTransactionStatusOk() (*string, bool)`

GetPreviousTransactionStatusOk returns a tuple with the PreviousTransactionStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreviousTransactionStatus

`func (o *SecureTransactionDetailDTO) SetPreviousTransactionStatus(v string)`

SetPreviousTransactionStatus sets PreviousTransactionStatus field to given value.

### HasPreviousTransactionStatus

`func (o *SecureTransactionDetailDTO) HasPreviousTransactionStatus() bool`

HasPreviousTransactionStatus returns a boolean if a field has been set.

### GetTransactionResult

`func (o *SecureTransactionDetailDTO) GetTransactionResult() TransactionPaymentResponseTransactionResult`

GetTransactionResult returns the TransactionResult field if non-nil, zero value otherwise.

### GetTransactionResultOk

`func (o *SecureTransactionDetailDTO) GetTransactionResultOk() (*TransactionPaymentResponseTransactionResult, bool)`

GetTransactionResultOk returns a tuple with the TransactionResult field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionResult

`func (o *SecureTransactionDetailDTO) SetTransactionResult(v TransactionPaymentResponseTransactionResult)`

SetTransactionResult sets TransactionResult field to given value.

### HasTransactionResult

`func (o *SecureTransactionDetailDTO) HasTransactionResult() bool`

HasTransactionResult returns a boolean if a field has been set.

### GetLevel

`func (o *SecureTransactionDetailDTO) GetLevel() float32`

GetLevel returns the Level field if non-nil, zero value otherwise.

### GetLevelOk

`func (o *SecureTransactionDetailDTO) GetLevelOk() (*float32, bool)`

GetLevelOk returns a tuple with the Level field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLevel

`func (o *SecureTransactionDetailDTO) SetLevel(v float32)`

SetLevel sets Level field to given value.

### HasLevel

`func (o *SecureTransactionDetailDTO) HasLevel() bool`

HasLevel returns a boolean if a field has been set.

### GetPartnerId

`func (o *SecureTransactionDetailDTO) GetPartnerId() string`

GetPartnerId returns the PartnerId field if non-nil, zero value otherwise.

### GetPartnerIdOk

`func (o *SecureTransactionDetailDTO) GetPartnerIdOk() (*string, bool)`

GetPartnerIdOk returns a tuple with the PartnerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerId

`func (o *SecureTransactionDetailDTO) SetPartnerId(v string)`

SetPartnerId sets PartnerId field to given value.

### HasPartnerId

`func (o *SecureTransactionDetailDTO) HasPartnerId() bool`

HasPartnerId returns a boolean if a field has been set.

### GetOrderId

`func (o *SecureTransactionDetailDTO) GetOrderId() string`

GetOrderId returns the OrderId field if non-nil, zero value otherwise.

### GetOrderIdOk

`func (o *SecureTransactionDetailDTO) GetOrderIdOk() (*string, bool)`

GetOrderIdOk returns a tuple with the OrderId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrderId

`func (o *SecureTransactionDetailDTO) SetOrderId(v string)`

SetOrderId sets OrderId field to given value.

### HasOrderId

`func (o *SecureTransactionDetailDTO) HasOrderId() bool`

HasOrderId returns a boolean if a field has been set.

### GetInvoiceId

`func (o *SecureTransactionDetailDTO) GetInvoiceId() string`

GetInvoiceId returns the InvoiceId field if non-nil, zero value otherwise.

### GetInvoiceIdOk

`func (o *SecureTransactionDetailDTO) GetInvoiceIdOk() (*string, bool)`

GetInvoiceIdOk returns a tuple with the InvoiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvoiceId

`func (o *SecureTransactionDetailDTO) SetInvoiceId(v string)`

SetInvoiceId sets InvoiceId field to given value.

### HasInvoiceId

`func (o *SecureTransactionDetailDTO) HasInvoiceId() bool`

HasInvoiceId returns a boolean if a field has been set.

### GetPaymentLinkId

`func (o *SecureTransactionDetailDTO) GetPaymentLinkId() string`

GetPaymentLinkId returns the PaymentLinkId field if non-nil, zero value otherwise.

### GetPaymentLinkIdOk

`func (o *SecureTransactionDetailDTO) GetPaymentLinkIdOk() (*string, bool)`

GetPaymentLinkIdOk returns a tuple with the PaymentLinkId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentLinkId

`func (o *SecureTransactionDetailDTO) SetPaymentLinkId(v string)`

SetPaymentLinkId sets PaymentLinkId field to given value.

### HasPaymentLinkId

`func (o *SecureTransactionDetailDTO) HasPaymentLinkId() bool`

HasPaymentLinkId returns a boolean if a field has been set.

### GetAdditionalFields

`func (o *SecureTransactionDetailDTO) GetAdditionalFields() string`

GetAdditionalFields returns the AdditionalFields field if non-nil, zero value otherwise.

### GetAdditionalFieldsOk

`func (o *SecureTransactionDetailDTO) GetAdditionalFieldsOk() (*string, bool)`

GetAdditionalFieldsOk returns a tuple with the AdditionalFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdditionalFields

`func (o *SecureTransactionDetailDTO) SetAdditionalFields(v string)`

SetAdditionalFields sets AdditionalFields field to given value.

### HasAdditionalFields

`func (o *SecureTransactionDetailDTO) HasAdditionalFields() bool`

HasAdditionalFields returns a boolean if a field has been set.

### GetSettlementDate

`func (o *SecureTransactionDetailDTO) GetSettlementDate() string`

GetSettlementDate returns the SettlementDate field if non-nil, zero value otherwise.

### GetSettlementDateOk

`func (o *SecureTransactionDetailDTO) GetSettlementDateOk() (*string, bool)`

GetSettlementDateOk returns a tuple with the SettlementDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSettlementDate

`func (o *SecureTransactionDetailDTO) SetSettlementDate(v string)`

SetSettlementDate sets SettlementDate field to given value.

### HasSettlementDate

`func (o *SecureTransactionDetailDTO) HasSettlementDate() bool`

HasSettlementDate returns a boolean if a field has been set.

### GetIssuer

`func (o *SecureTransactionDetailDTO) GetIssuer() string`

GetIssuer returns the Issuer field if non-nil, zero value otherwise.

### GetIssuerOk

`func (o *SecureTransactionDetailDTO) GetIssuerOk() (*string, bool)`

GetIssuerOk returns a tuple with the Issuer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIssuer

`func (o *SecureTransactionDetailDTO) SetIssuer(v string)`

SetIssuer sets Issuer field to given value.

### HasIssuer

`func (o *SecureTransactionDetailDTO) HasIssuer() bool`

HasIssuer returns a boolean if a field has been set.

### GetPaymentReference

`func (o *SecureTransactionDetailDTO) GetPaymentReference() string`

GetPaymentReference returns the PaymentReference field if non-nil, zero value otherwise.

### GetPaymentReferenceOk

`func (o *SecureTransactionDetailDTO) GetPaymentReferenceOk() (*string, bool)`

GetPaymentReferenceOk returns a tuple with the PaymentReference field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentReference

`func (o *SecureTransactionDetailDTO) SetPaymentReference(v string)`

SetPaymentReference sets PaymentReference field to given value.

### HasPaymentReference

`func (o *SecureTransactionDetailDTO) HasPaymentReference() bool`

HasPaymentReference returns a boolean if a field has been set.

### GetRefundReference

`func (o *SecureTransactionDetailDTO) GetRefundReference() string`

GetRefundReference returns the RefundReference field if non-nil, zero value otherwise.

### GetRefundReferenceOk

`func (o *SecureTransactionDetailDTO) GetRefundReferenceOk() (*string, bool)`

GetRefundReferenceOk returns a tuple with the RefundReference field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefundReference

`func (o *SecureTransactionDetailDTO) SetRefundReference(v string)`

SetRefundReference sets RefundReference field to given value.

### HasRefundReference

`func (o *SecureTransactionDetailDTO) HasRefundReference() bool`

HasRefundReference returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



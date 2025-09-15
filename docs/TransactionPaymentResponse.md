# TransactionPaymentResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TransactionId** | Pointer to **string** |  | [optional] 
**TransactionCode** | Pointer to **string** |  | [optional] 
**BillingContact** | Pointer to [**TransactionPaymentResponseBillingContact**](TransactionPaymentResponseBillingContact.md) |  | [optional] 
**TransactionDate** | Pointer to **string** |  | [optional] 
**MerchantId** | Pointer to **string** |  | [optional] 
**IpAddress** | Pointer to **string** |  | [optional] 
**ChannelType** | Pointer to **string** |  | [optional] 
**ProcessMethod** | Pointer to **string** |  | [optional] 
**ProcessorName** | Pointer to **string** |  | [optional] 
**TransactionOrigin** | Pointer to **string** |  | [optional] 
**RefundOrigin** | Pointer to [**TransactionPaymentResponseRefundOrigin**](TransactionPaymentResponseRefundOrigin.md) |  | [optional] 
**AchTenderInfo** | Pointer to [**TransactionPaymentResponseAchTenderInfo**](TransactionPaymentResponseAchTenderInfo.md) |  | [optional] 
**CcTenderInfo** | Pointer to [**TransactionPaymentResponseCcTenderInfo**](TransactionPaymentResponseCcTenderInfo.md) |  | [optional] 
**DebitCardTenderInfo** | Pointer to [**TransactionPaymentResponseCcTenderInfo**](TransactionPaymentResponseCcTenderInfo.md) |  | [optional] 
**ReferenceCustomerId** | Pointer to **string** |  | [optional] 
**InvoiceNo** | Pointer to **string** |  | [optional] 
**ReferenceNo** | Pointer to **string** |  | [optional] 
**Remarks** | Pointer to **string** |  | [optional] 
**TerminalId** | Pointer to **string** |  | [optional] 
**TransactionStatus** | Pointer to **string** |  | [optional] 
**TransactionResult** | Pointer to [**TransactionPaymentResponseTransactionResult**](TransactionPaymentResponseTransactionResult.md) |  | [optional] 
**InvoiceId** | Pointer to **string** |  | [optional] 
**PaymentLinkId** | Pointer to **string** |  | [optional] 
**AdditionalFields** | Pointer to **string** |  | [optional] 
**SettlementDate** | Pointer to **string** |  | [optional] 
**Issuer** | Pointer to **string** |  | [optional] 
**PaymentType** | Pointer to **string** |  | [optional] 
**PaymentCategory** | Pointer to **string** |  | [optional] 
**TransactionEntitySplitResponses** | Pointer to [**[]TransactionPaymentResponseTransactionEntitySplitResponsesInner**](TransactionPaymentResponseTransactionEntitySplitResponsesInner.md) |  | [optional] 
**PaymentDescription** | Pointer to **string** |  | [optional] 
**RefundTransactions** | Pointer to [**TransactionPaymentResponseRefundTransactions**](TransactionPaymentResponseRefundTransactions.md) |  | [optional] 
**ChargebackTargetAccount** | Pointer to **string** |  | [optional] 
**UserId** | Pointer to **string** |  | [optional] 
**UserName** | Pointer to **string** |  | [optional] 
**ChargeBackAmount** | Pointer to **NullableFloat32** |  | [optional] 
**SuppressTechnologyFee** | Pointer to **bool** |  | [optional] 

## Methods

### NewTransactionPaymentResponse

`func NewTransactionPaymentResponse() *TransactionPaymentResponse`

NewTransactionPaymentResponse instantiates a new TransactionPaymentResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTransactionPaymentResponseWithDefaults

`func NewTransactionPaymentResponseWithDefaults() *TransactionPaymentResponse`

NewTransactionPaymentResponseWithDefaults instantiates a new TransactionPaymentResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTransactionId

`func (o *TransactionPaymentResponse) GetTransactionId() string`

GetTransactionId returns the TransactionId field if non-nil, zero value otherwise.

### GetTransactionIdOk

`func (o *TransactionPaymentResponse) GetTransactionIdOk() (*string, bool)`

GetTransactionIdOk returns a tuple with the TransactionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionId

`func (o *TransactionPaymentResponse) SetTransactionId(v string)`

SetTransactionId sets TransactionId field to given value.

### HasTransactionId

`func (o *TransactionPaymentResponse) HasTransactionId() bool`

HasTransactionId returns a boolean if a field has been set.

### GetTransactionCode

`func (o *TransactionPaymentResponse) GetTransactionCode() string`

GetTransactionCode returns the TransactionCode field if non-nil, zero value otherwise.

### GetTransactionCodeOk

`func (o *TransactionPaymentResponse) GetTransactionCodeOk() (*string, bool)`

GetTransactionCodeOk returns a tuple with the TransactionCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionCode

`func (o *TransactionPaymentResponse) SetTransactionCode(v string)`

SetTransactionCode sets TransactionCode field to given value.

### HasTransactionCode

`func (o *TransactionPaymentResponse) HasTransactionCode() bool`

HasTransactionCode returns a boolean if a field has been set.

### GetBillingContact

`func (o *TransactionPaymentResponse) GetBillingContact() TransactionPaymentResponseBillingContact`

GetBillingContact returns the BillingContact field if non-nil, zero value otherwise.

### GetBillingContactOk

`func (o *TransactionPaymentResponse) GetBillingContactOk() (*TransactionPaymentResponseBillingContact, bool)`

GetBillingContactOk returns a tuple with the BillingContact field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBillingContact

`func (o *TransactionPaymentResponse) SetBillingContact(v TransactionPaymentResponseBillingContact)`

SetBillingContact sets BillingContact field to given value.

### HasBillingContact

`func (o *TransactionPaymentResponse) HasBillingContact() bool`

HasBillingContact returns a boolean if a field has been set.

### GetTransactionDate

`func (o *TransactionPaymentResponse) GetTransactionDate() string`

GetTransactionDate returns the TransactionDate field if non-nil, zero value otherwise.

### GetTransactionDateOk

`func (o *TransactionPaymentResponse) GetTransactionDateOk() (*string, bool)`

GetTransactionDateOk returns a tuple with the TransactionDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionDate

`func (o *TransactionPaymentResponse) SetTransactionDate(v string)`

SetTransactionDate sets TransactionDate field to given value.

### HasTransactionDate

`func (o *TransactionPaymentResponse) HasTransactionDate() bool`

HasTransactionDate returns a boolean if a field has been set.

### GetMerchantId

`func (o *TransactionPaymentResponse) GetMerchantId() string`

GetMerchantId returns the MerchantId field if non-nil, zero value otherwise.

### GetMerchantIdOk

`func (o *TransactionPaymentResponse) GetMerchantIdOk() (*string, bool)`

GetMerchantIdOk returns a tuple with the MerchantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMerchantId

`func (o *TransactionPaymentResponse) SetMerchantId(v string)`

SetMerchantId sets MerchantId field to given value.

### HasMerchantId

`func (o *TransactionPaymentResponse) HasMerchantId() bool`

HasMerchantId returns a boolean if a field has been set.

### GetIpAddress

`func (o *TransactionPaymentResponse) GetIpAddress() string`

GetIpAddress returns the IpAddress field if non-nil, zero value otherwise.

### GetIpAddressOk

`func (o *TransactionPaymentResponse) GetIpAddressOk() (*string, bool)`

GetIpAddressOk returns a tuple with the IpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddress

`func (o *TransactionPaymentResponse) SetIpAddress(v string)`

SetIpAddress sets IpAddress field to given value.

### HasIpAddress

`func (o *TransactionPaymentResponse) HasIpAddress() bool`

HasIpAddress returns a boolean if a field has been set.

### GetChannelType

`func (o *TransactionPaymentResponse) GetChannelType() string`

GetChannelType returns the ChannelType field if non-nil, zero value otherwise.

### GetChannelTypeOk

`func (o *TransactionPaymentResponse) GetChannelTypeOk() (*string, bool)`

GetChannelTypeOk returns a tuple with the ChannelType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelType

`func (o *TransactionPaymentResponse) SetChannelType(v string)`

SetChannelType sets ChannelType field to given value.

### HasChannelType

`func (o *TransactionPaymentResponse) HasChannelType() bool`

HasChannelType returns a boolean if a field has been set.

### GetProcessMethod

`func (o *TransactionPaymentResponse) GetProcessMethod() string`

GetProcessMethod returns the ProcessMethod field if non-nil, zero value otherwise.

### GetProcessMethodOk

`func (o *TransactionPaymentResponse) GetProcessMethodOk() (*string, bool)`

GetProcessMethodOk returns a tuple with the ProcessMethod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessMethod

`func (o *TransactionPaymentResponse) SetProcessMethod(v string)`

SetProcessMethod sets ProcessMethod field to given value.

### HasProcessMethod

`func (o *TransactionPaymentResponse) HasProcessMethod() bool`

HasProcessMethod returns a boolean if a field has been set.

### GetProcessorName

`func (o *TransactionPaymentResponse) GetProcessorName() string`

GetProcessorName returns the ProcessorName field if non-nil, zero value otherwise.

### GetProcessorNameOk

`func (o *TransactionPaymentResponse) GetProcessorNameOk() (*string, bool)`

GetProcessorNameOk returns a tuple with the ProcessorName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessorName

`func (o *TransactionPaymentResponse) SetProcessorName(v string)`

SetProcessorName sets ProcessorName field to given value.

### HasProcessorName

`func (o *TransactionPaymentResponse) HasProcessorName() bool`

HasProcessorName returns a boolean if a field has been set.

### GetTransactionOrigin

`func (o *TransactionPaymentResponse) GetTransactionOrigin() string`

GetTransactionOrigin returns the TransactionOrigin field if non-nil, zero value otherwise.

### GetTransactionOriginOk

`func (o *TransactionPaymentResponse) GetTransactionOriginOk() (*string, bool)`

GetTransactionOriginOk returns a tuple with the TransactionOrigin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionOrigin

`func (o *TransactionPaymentResponse) SetTransactionOrigin(v string)`

SetTransactionOrigin sets TransactionOrigin field to given value.

### HasTransactionOrigin

`func (o *TransactionPaymentResponse) HasTransactionOrigin() bool`

HasTransactionOrigin returns a boolean if a field has been set.

### GetRefundOrigin

`func (o *TransactionPaymentResponse) GetRefundOrigin() TransactionPaymentResponseRefundOrigin`

GetRefundOrigin returns the RefundOrigin field if non-nil, zero value otherwise.

### GetRefundOriginOk

`func (o *TransactionPaymentResponse) GetRefundOriginOk() (*TransactionPaymentResponseRefundOrigin, bool)`

GetRefundOriginOk returns a tuple with the RefundOrigin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefundOrigin

`func (o *TransactionPaymentResponse) SetRefundOrigin(v TransactionPaymentResponseRefundOrigin)`

SetRefundOrigin sets RefundOrigin field to given value.

### HasRefundOrigin

`func (o *TransactionPaymentResponse) HasRefundOrigin() bool`

HasRefundOrigin returns a boolean if a field has been set.

### GetAchTenderInfo

`func (o *TransactionPaymentResponse) GetAchTenderInfo() TransactionPaymentResponseAchTenderInfo`

GetAchTenderInfo returns the AchTenderInfo field if non-nil, zero value otherwise.

### GetAchTenderInfoOk

`func (o *TransactionPaymentResponse) GetAchTenderInfoOk() (*TransactionPaymentResponseAchTenderInfo, bool)`

GetAchTenderInfoOk returns a tuple with the AchTenderInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAchTenderInfo

`func (o *TransactionPaymentResponse) SetAchTenderInfo(v TransactionPaymentResponseAchTenderInfo)`

SetAchTenderInfo sets AchTenderInfo field to given value.

### HasAchTenderInfo

`func (o *TransactionPaymentResponse) HasAchTenderInfo() bool`

HasAchTenderInfo returns a boolean if a field has been set.

### GetCcTenderInfo

`func (o *TransactionPaymentResponse) GetCcTenderInfo() TransactionPaymentResponseCcTenderInfo`

GetCcTenderInfo returns the CcTenderInfo field if non-nil, zero value otherwise.

### GetCcTenderInfoOk

`func (o *TransactionPaymentResponse) GetCcTenderInfoOk() (*TransactionPaymentResponseCcTenderInfo, bool)`

GetCcTenderInfoOk returns a tuple with the CcTenderInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCcTenderInfo

`func (o *TransactionPaymentResponse) SetCcTenderInfo(v TransactionPaymentResponseCcTenderInfo)`

SetCcTenderInfo sets CcTenderInfo field to given value.

### HasCcTenderInfo

`func (o *TransactionPaymentResponse) HasCcTenderInfo() bool`

HasCcTenderInfo returns a boolean if a field has been set.

### GetDebitCardTenderInfo

`func (o *TransactionPaymentResponse) GetDebitCardTenderInfo() TransactionPaymentResponseCcTenderInfo`

GetDebitCardTenderInfo returns the DebitCardTenderInfo field if non-nil, zero value otherwise.

### GetDebitCardTenderInfoOk

`func (o *TransactionPaymentResponse) GetDebitCardTenderInfoOk() (*TransactionPaymentResponseCcTenderInfo, bool)`

GetDebitCardTenderInfoOk returns a tuple with the DebitCardTenderInfo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDebitCardTenderInfo

`func (o *TransactionPaymentResponse) SetDebitCardTenderInfo(v TransactionPaymentResponseCcTenderInfo)`

SetDebitCardTenderInfo sets DebitCardTenderInfo field to given value.

### HasDebitCardTenderInfo

`func (o *TransactionPaymentResponse) HasDebitCardTenderInfo() bool`

HasDebitCardTenderInfo returns a boolean if a field has been set.

### GetReferenceCustomerId

`func (o *TransactionPaymentResponse) GetReferenceCustomerId() string`

GetReferenceCustomerId returns the ReferenceCustomerId field if non-nil, zero value otherwise.

### GetReferenceCustomerIdOk

`func (o *TransactionPaymentResponse) GetReferenceCustomerIdOk() (*string, bool)`

GetReferenceCustomerIdOk returns a tuple with the ReferenceCustomerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferenceCustomerId

`func (o *TransactionPaymentResponse) SetReferenceCustomerId(v string)`

SetReferenceCustomerId sets ReferenceCustomerId field to given value.

### HasReferenceCustomerId

`func (o *TransactionPaymentResponse) HasReferenceCustomerId() bool`

HasReferenceCustomerId returns a boolean if a field has been set.

### GetInvoiceNo

`func (o *TransactionPaymentResponse) GetInvoiceNo() string`

GetInvoiceNo returns the InvoiceNo field if non-nil, zero value otherwise.

### GetInvoiceNoOk

`func (o *TransactionPaymentResponse) GetInvoiceNoOk() (*string, bool)`

GetInvoiceNoOk returns a tuple with the InvoiceNo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvoiceNo

`func (o *TransactionPaymentResponse) SetInvoiceNo(v string)`

SetInvoiceNo sets InvoiceNo field to given value.

### HasInvoiceNo

`func (o *TransactionPaymentResponse) HasInvoiceNo() bool`

HasInvoiceNo returns a boolean if a field has been set.

### GetReferenceNo

`func (o *TransactionPaymentResponse) GetReferenceNo() string`

GetReferenceNo returns the ReferenceNo field if non-nil, zero value otherwise.

### GetReferenceNoOk

`func (o *TransactionPaymentResponse) GetReferenceNoOk() (*string, bool)`

GetReferenceNoOk returns a tuple with the ReferenceNo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferenceNo

`func (o *TransactionPaymentResponse) SetReferenceNo(v string)`

SetReferenceNo sets ReferenceNo field to given value.

### HasReferenceNo

`func (o *TransactionPaymentResponse) HasReferenceNo() bool`

HasReferenceNo returns a boolean if a field has been set.

### GetRemarks

`func (o *TransactionPaymentResponse) GetRemarks() string`

GetRemarks returns the Remarks field if non-nil, zero value otherwise.

### GetRemarksOk

`func (o *TransactionPaymentResponse) GetRemarksOk() (*string, bool)`

GetRemarksOk returns a tuple with the Remarks field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRemarks

`func (o *TransactionPaymentResponse) SetRemarks(v string)`

SetRemarks sets Remarks field to given value.

### HasRemarks

`func (o *TransactionPaymentResponse) HasRemarks() bool`

HasRemarks returns a boolean if a field has been set.

### GetTerminalId

`func (o *TransactionPaymentResponse) GetTerminalId() string`

GetTerminalId returns the TerminalId field if non-nil, zero value otherwise.

### GetTerminalIdOk

`func (o *TransactionPaymentResponse) GetTerminalIdOk() (*string, bool)`

GetTerminalIdOk returns a tuple with the TerminalId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTerminalId

`func (o *TransactionPaymentResponse) SetTerminalId(v string)`

SetTerminalId sets TerminalId field to given value.

### HasTerminalId

`func (o *TransactionPaymentResponse) HasTerminalId() bool`

HasTerminalId returns a boolean if a field has been set.

### GetTransactionStatus

`func (o *TransactionPaymentResponse) GetTransactionStatus() string`

GetTransactionStatus returns the TransactionStatus field if non-nil, zero value otherwise.

### GetTransactionStatusOk

`func (o *TransactionPaymentResponse) GetTransactionStatusOk() (*string, bool)`

GetTransactionStatusOk returns a tuple with the TransactionStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionStatus

`func (o *TransactionPaymentResponse) SetTransactionStatus(v string)`

SetTransactionStatus sets TransactionStatus field to given value.

### HasTransactionStatus

`func (o *TransactionPaymentResponse) HasTransactionStatus() bool`

HasTransactionStatus returns a boolean if a field has been set.

### GetTransactionResult

`func (o *TransactionPaymentResponse) GetTransactionResult() TransactionPaymentResponseTransactionResult`

GetTransactionResult returns the TransactionResult field if non-nil, zero value otherwise.

### GetTransactionResultOk

`func (o *TransactionPaymentResponse) GetTransactionResultOk() (*TransactionPaymentResponseTransactionResult, bool)`

GetTransactionResultOk returns a tuple with the TransactionResult field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionResult

`func (o *TransactionPaymentResponse) SetTransactionResult(v TransactionPaymentResponseTransactionResult)`

SetTransactionResult sets TransactionResult field to given value.

### HasTransactionResult

`func (o *TransactionPaymentResponse) HasTransactionResult() bool`

HasTransactionResult returns a boolean if a field has been set.

### GetInvoiceId

`func (o *TransactionPaymentResponse) GetInvoiceId() string`

GetInvoiceId returns the InvoiceId field if non-nil, zero value otherwise.

### GetInvoiceIdOk

`func (o *TransactionPaymentResponse) GetInvoiceIdOk() (*string, bool)`

GetInvoiceIdOk returns a tuple with the InvoiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvoiceId

`func (o *TransactionPaymentResponse) SetInvoiceId(v string)`

SetInvoiceId sets InvoiceId field to given value.

### HasInvoiceId

`func (o *TransactionPaymentResponse) HasInvoiceId() bool`

HasInvoiceId returns a boolean if a field has been set.

### GetPaymentLinkId

`func (o *TransactionPaymentResponse) GetPaymentLinkId() string`

GetPaymentLinkId returns the PaymentLinkId field if non-nil, zero value otherwise.

### GetPaymentLinkIdOk

`func (o *TransactionPaymentResponse) GetPaymentLinkIdOk() (*string, bool)`

GetPaymentLinkIdOk returns a tuple with the PaymentLinkId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentLinkId

`func (o *TransactionPaymentResponse) SetPaymentLinkId(v string)`

SetPaymentLinkId sets PaymentLinkId field to given value.

### HasPaymentLinkId

`func (o *TransactionPaymentResponse) HasPaymentLinkId() bool`

HasPaymentLinkId returns a boolean if a field has been set.

### GetAdditionalFields

`func (o *TransactionPaymentResponse) GetAdditionalFields() string`

GetAdditionalFields returns the AdditionalFields field if non-nil, zero value otherwise.

### GetAdditionalFieldsOk

`func (o *TransactionPaymentResponse) GetAdditionalFieldsOk() (*string, bool)`

GetAdditionalFieldsOk returns a tuple with the AdditionalFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdditionalFields

`func (o *TransactionPaymentResponse) SetAdditionalFields(v string)`

SetAdditionalFields sets AdditionalFields field to given value.

### HasAdditionalFields

`func (o *TransactionPaymentResponse) HasAdditionalFields() bool`

HasAdditionalFields returns a boolean if a field has been set.

### GetSettlementDate

`func (o *TransactionPaymentResponse) GetSettlementDate() string`

GetSettlementDate returns the SettlementDate field if non-nil, zero value otherwise.

### GetSettlementDateOk

`func (o *TransactionPaymentResponse) GetSettlementDateOk() (*string, bool)`

GetSettlementDateOk returns a tuple with the SettlementDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSettlementDate

`func (o *TransactionPaymentResponse) SetSettlementDate(v string)`

SetSettlementDate sets SettlementDate field to given value.

### HasSettlementDate

`func (o *TransactionPaymentResponse) HasSettlementDate() bool`

HasSettlementDate returns a boolean if a field has been set.

### GetIssuer

`func (o *TransactionPaymentResponse) GetIssuer() string`

GetIssuer returns the Issuer field if non-nil, zero value otherwise.

### GetIssuerOk

`func (o *TransactionPaymentResponse) GetIssuerOk() (*string, bool)`

GetIssuerOk returns a tuple with the Issuer field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIssuer

`func (o *TransactionPaymentResponse) SetIssuer(v string)`

SetIssuer sets Issuer field to given value.

### HasIssuer

`func (o *TransactionPaymentResponse) HasIssuer() bool`

HasIssuer returns a boolean if a field has been set.

### GetPaymentType

`func (o *TransactionPaymentResponse) GetPaymentType() string`

GetPaymentType returns the PaymentType field if non-nil, zero value otherwise.

### GetPaymentTypeOk

`func (o *TransactionPaymentResponse) GetPaymentTypeOk() (*string, bool)`

GetPaymentTypeOk returns a tuple with the PaymentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentType

`func (o *TransactionPaymentResponse) SetPaymentType(v string)`

SetPaymentType sets PaymentType field to given value.

### HasPaymentType

`func (o *TransactionPaymentResponse) HasPaymentType() bool`

HasPaymentType returns a boolean if a field has been set.

### GetPaymentCategory

`func (o *TransactionPaymentResponse) GetPaymentCategory() string`

GetPaymentCategory returns the PaymentCategory field if non-nil, zero value otherwise.

### GetPaymentCategoryOk

`func (o *TransactionPaymentResponse) GetPaymentCategoryOk() (*string, bool)`

GetPaymentCategoryOk returns a tuple with the PaymentCategory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentCategory

`func (o *TransactionPaymentResponse) SetPaymentCategory(v string)`

SetPaymentCategory sets PaymentCategory field to given value.

### HasPaymentCategory

`func (o *TransactionPaymentResponse) HasPaymentCategory() bool`

HasPaymentCategory returns a boolean if a field has been set.

### GetTransactionEntitySplitResponses

`func (o *TransactionPaymentResponse) GetTransactionEntitySplitResponses() []TransactionPaymentResponseTransactionEntitySplitResponsesInner`

GetTransactionEntitySplitResponses returns the TransactionEntitySplitResponses field if non-nil, zero value otherwise.

### GetTransactionEntitySplitResponsesOk

`func (o *TransactionPaymentResponse) GetTransactionEntitySplitResponsesOk() (*[]TransactionPaymentResponseTransactionEntitySplitResponsesInner, bool)`

GetTransactionEntitySplitResponsesOk returns a tuple with the TransactionEntitySplitResponses field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionEntitySplitResponses

`func (o *TransactionPaymentResponse) SetTransactionEntitySplitResponses(v []TransactionPaymentResponseTransactionEntitySplitResponsesInner)`

SetTransactionEntitySplitResponses sets TransactionEntitySplitResponses field to given value.

### HasTransactionEntitySplitResponses

`func (o *TransactionPaymentResponse) HasTransactionEntitySplitResponses() bool`

HasTransactionEntitySplitResponses returns a boolean if a field has been set.

### GetPaymentDescription

`func (o *TransactionPaymentResponse) GetPaymentDescription() string`

GetPaymentDescription returns the PaymentDescription field if non-nil, zero value otherwise.

### GetPaymentDescriptionOk

`func (o *TransactionPaymentResponse) GetPaymentDescriptionOk() (*string, bool)`

GetPaymentDescriptionOk returns a tuple with the PaymentDescription field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentDescription

`func (o *TransactionPaymentResponse) SetPaymentDescription(v string)`

SetPaymentDescription sets PaymentDescription field to given value.

### HasPaymentDescription

`func (o *TransactionPaymentResponse) HasPaymentDescription() bool`

HasPaymentDescription returns a boolean if a field has been set.

### GetRefundTransactions

`func (o *TransactionPaymentResponse) GetRefundTransactions() TransactionPaymentResponseRefundTransactions`

GetRefundTransactions returns the RefundTransactions field if non-nil, zero value otherwise.

### GetRefundTransactionsOk

`func (o *TransactionPaymentResponse) GetRefundTransactionsOk() (*TransactionPaymentResponseRefundTransactions, bool)`

GetRefundTransactionsOk returns a tuple with the RefundTransactions field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefundTransactions

`func (o *TransactionPaymentResponse) SetRefundTransactions(v TransactionPaymentResponseRefundTransactions)`

SetRefundTransactions sets RefundTransactions field to given value.

### HasRefundTransactions

`func (o *TransactionPaymentResponse) HasRefundTransactions() bool`

HasRefundTransactions returns a boolean if a field has been set.

### GetChargebackTargetAccount

`func (o *TransactionPaymentResponse) GetChargebackTargetAccount() string`

GetChargebackTargetAccount returns the ChargebackTargetAccount field if non-nil, zero value otherwise.

### GetChargebackTargetAccountOk

`func (o *TransactionPaymentResponse) GetChargebackTargetAccountOk() (*string, bool)`

GetChargebackTargetAccountOk returns a tuple with the ChargebackTargetAccount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargebackTargetAccount

`func (o *TransactionPaymentResponse) SetChargebackTargetAccount(v string)`

SetChargebackTargetAccount sets ChargebackTargetAccount field to given value.

### HasChargebackTargetAccount

`func (o *TransactionPaymentResponse) HasChargebackTargetAccount() bool`

HasChargebackTargetAccount returns a boolean if a field has been set.

### GetUserId

`func (o *TransactionPaymentResponse) GetUserId() string`

GetUserId returns the UserId field if non-nil, zero value otherwise.

### GetUserIdOk

`func (o *TransactionPaymentResponse) GetUserIdOk() (*string, bool)`

GetUserIdOk returns a tuple with the UserId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserId

`func (o *TransactionPaymentResponse) SetUserId(v string)`

SetUserId sets UserId field to given value.

### HasUserId

`func (o *TransactionPaymentResponse) HasUserId() bool`

HasUserId returns a boolean if a field has been set.

### GetUserName

`func (o *TransactionPaymentResponse) GetUserName() string`

GetUserName returns the UserName field if non-nil, zero value otherwise.

### GetUserNameOk

`func (o *TransactionPaymentResponse) GetUserNameOk() (*string, bool)`

GetUserNameOk returns a tuple with the UserName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUserName

`func (o *TransactionPaymentResponse) SetUserName(v string)`

SetUserName sets UserName field to given value.

### HasUserName

`func (o *TransactionPaymentResponse) HasUserName() bool`

HasUserName returns a boolean if a field has been set.

### GetChargeBackAmount

`func (o *TransactionPaymentResponse) GetChargeBackAmount() float32`

GetChargeBackAmount returns the ChargeBackAmount field if non-nil, zero value otherwise.

### GetChargeBackAmountOk

`func (o *TransactionPaymentResponse) GetChargeBackAmountOk() (*float32, bool)`

GetChargeBackAmountOk returns a tuple with the ChargeBackAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChargeBackAmount

`func (o *TransactionPaymentResponse) SetChargeBackAmount(v float32)`

SetChargeBackAmount sets ChargeBackAmount field to given value.

### HasChargeBackAmount

`func (o *TransactionPaymentResponse) HasChargeBackAmount() bool`

HasChargeBackAmount returns a boolean if a field has been set.

### SetChargeBackAmountNil

`func (o *TransactionPaymentResponse) SetChargeBackAmountNil(b bool)`

 SetChargeBackAmountNil sets the value for ChargeBackAmount to be an explicit nil

### UnsetChargeBackAmount
`func (o *TransactionPaymentResponse) UnsetChargeBackAmount()`

UnsetChargeBackAmount ensures that no value is present for ChargeBackAmount, not even an explicit nil
### GetSuppressTechnologyFee

`func (o *TransactionPaymentResponse) GetSuppressTechnologyFee() bool`

GetSuppressTechnologyFee returns the SuppressTechnologyFee field if non-nil, zero value otherwise.

### GetSuppressTechnologyFeeOk

`func (o *TransactionPaymentResponse) GetSuppressTechnologyFeeOk() (*bool, bool)`

GetSuppressTechnologyFeeOk returns a tuple with the SuppressTechnologyFee field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuppressTechnologyFee

`func (o *TransactionPaymentResponse) SetSuppressTechnologyFee(v bool)`

SetSuppressTechnologyFee sets SuppressTechnologyFee field to given value.

### HasSuppressTechnologyFee

`func (o *TransactionPaymentResponse) HasSuppressTechnologyFee() bool`

HasSuppressTechnologyFee returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



# TransactionDetailResponseRefundTransactionsDataInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TransactionId** | Pointer to **string** |  | [optional] 
**MaskedMerchantId** | Pointer to **string** |  | [optional] 
**IpAddress** | Pointer to **string** |  | [optional] 
**TransactionDate** | Pointer to **string** |  | [optional] 
**OperationType** | Pointer to **string** |  | [optional] 
**ChannelType** | Pointer to **string** |  | [optional] 
**ProcessMethod** | Pointer to **string** |  | [optional] 
**IsDebit** | Pointer to **bool** |  | [optional] 
**ReferenceTransactionId** | Pointer to **string** |  | [optional] 
**ReferenceCustomerId** | Pointer to **int32** |  | [optional] 
**MaskedReferenceCustomerId** | Pointer to **string** |  | [optional] 
**CustomerAccountId** | Pointer to **int32** |  | [optional] 
**MaskedCustomerAccountId** | Pointer to **string** |  | [optional] 
**RecurringId** | Pointer to **int32** |  | [optional] 
**MaskedRecurringId** | Pointer to **string** |  | [optional] 
**BatchId** | Pointer to **int32** |  | [optional] 
**TransactionStatus** | Pointer to **string** |  | [optional] 
**SettlementDate** | Pointer to **string** |  | [optional] 
**AuthCode** | Pointer to **string** |  | [optional] 
**CardNumber** | Pointer to **string** |  | [optional] 
**AccountNumber** | Pointer to **string** |  | [optional] 
**BinNumber** | Pointer to **string** |  | [optional] 
**ChequeNumber** | Pointer to **string** |  | [optional] 
**RoutingNumber** | Pointer to **string** |  | [optional] 
**NameOnCheckOrCard** | Pointer to **string** |  | [optional] 
**AccountHolderName** | Pointer to **string** |  | [optional] 
**AccountCategory** | Pointer to **string** |  | [optional] 
**TrainingMode** | Pointer to **bool** |  | [optional] 
**Amount** | Pointer to **float32** |  | [optional] 
**TipAmount** | Pointer to **float32** |  | [optional] 
**ConvenienceAmount** | Pointer to **float32** |  | [optional] 
**CaptureAmount** | Pointer to **float32** |  | [optional] 
**TaxPercent** | Pointer to **float32** |  | [optional] 
**TaxAmount** | Pointer to **float32** |  | [optional] 
**CardType** | Pointer to **string** |  | [optional] 
**CreatedOn** | Pointer to **string** |  | [optional] 
**CreatedBy** | Pointer to **string** |  | [optional] 
**ModifiedOn** | Pointer to **string** |  | [optional] 
**ModifiedBy** | Pointer to **string** |  | [optional] 
**CustomerName** | Pointer to **string** |  | [optional] 
**PartnerId** | Pointer to **int32** |  | [optional] 
**MaskedPartnerId** | Pointer to **string** |  | [optional] 
**PartnerName** | Pointer to **string** |  | [optional] 
**OrderId** | Pointer to **int32** |  | [optional] 
**MaskedOrderId** | Pointer to **string** |  | [optional] 
**InvoiceId** | Pointer to **int32** |  | [optional] 
**MaskedInvoiceId** | Pointer to **string** |  | [optional] 
**PaymentLinkId** | Pointer to **int32** |  | [optional] 
**MaskedPaymentLinkId** | Pointer to **string** |  | [optional] 
**ReferenceNo** | Pointer to **string** |  | [optional] 
**ProcessorName** | Pointer to **string** |  | [optional] 
**ProcessorDisplayName** | Pointer to **string** |  | [optional] 
**ProcessorCode** | Pointer to **string** |  | [optional] 
**Verification2Code** | Pointer to **string** |  | [optional] 
**TransactionOrigin** | Pointer to **string** |  | [optional] 
**PreviousTransactionStatus** | Pointer to **string** |  | [optional] 
**TraceNumber** | Pointer to **string** |  | [optional] 
**MerchantReference** | Pointer to **string** |  | [optional] 
**AdditionaFields** | Pointer to **string** |  | [optional] 
**AdjustmentValue** | Pointer to **float32** |  | [optional] 
**AdjustmentFixedValue** | Pointer to **float32** |  | [optional] 
**AdjustmentAmount** | Pointer to **float32** |  | [optional] 
**AdjustmentDisplayName** | Pointer to **string** |  | [optional] 
**AdjustmentDescriptorMessage** | Pointer to **string** |  | [optional] 
**PaymentAdjustmentType** | Pointer to **string** |  | [optional] 
**CommissionType** | Pointer to **string** |  | [optional] 
**CommissionValue** | Pointer to **float32** |  | [optional] 
**CommissionFixedValue** | Pointer to **float32** |  | [optional] 
**AccountToken** | Pointer to **string** |  | [optional] 
**PaymentType** | Pointer to **string** |  | [optional] 
**PaymentCategory** | Pointer to **string** |  | [optional] 
**RefundReason** | Pointer to **string** |  | [optional] 
**RefundDetail** | Pointer to **string** |  | [optional] 
**RefundType** | Pointer to **string** |  | [optional] 

## Methods

### NewTransactionDetailResponseRefundTransactionsDataInner

`func NewTransactionDetailResponseRefundTransactionsDataInner() *TransactionDetailResponseRefundTransactionsDataInner`

NewTransactionDetailResponseRefundTransactionsDataInner instantiates a new TransactionDetailResponseRefundTransactionsDataInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTransactionDetailResponseRefundTransactionsDataInnerWithDefaults

`func NewTransactionDetailResponseRefundTransactionsDataInnerWithDefaults() *TransactionDetailResponseRefundTransactionsDataInner`

NewTransactionDetailResponseRefundTransactionsDataInnerWithDefaults instantiates a new TransactionDetailResponseRefundTransactionsDataInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTransactionId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetTransactionId() string`

GetTransactionId returns the TransactionId field if non-nil, zero value otherwise.

### GetTransactionIdOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetTransactionIdOk() (*string, bool)`

GetTransactionIdOk returns a tuple with the TransactionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetTransactionId(v string)`

SetTransactionId sets TransactionId field to given value.

### HasTransactionId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasTransactionId() bool`

HasTransactionId returns a boolean if a field has been set.

### GetMaskedMerchantId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetMaskedMerchantId() string`

GetMaskedMerchantId returns the MaskedMerchantId field if non-nil, zero value otherwise.

### GetMaskedMerchantIdOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetMaskedMerchantIdOk() (*string, bool)`

GetMaskedMerchantIdOk returns a tuple with the MaskedMerchantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaskedMerchantId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetMaskedMerchantId(v string)`

SetMaskedMerchantId sets MaskedMerchantId field to given value.

### HasMaskedMerchantId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasMaskedMerchantId() bool`

HasMaskedMerchantId returns a boolean if a field has been set.

### GetIpAddress

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetIpAddress() string`

GetIpAddress returns the IpAddress field if non-nil, zero value otherwise.

### GetIpAddressOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetIpAddressOk() (*string, bool)`

GetIpAddressOk returns a tuple with the IpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddress

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetIpAddress(v string)`

SetIpAddress sets IpAddress field to given value.

### HasIpAddress

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasIpAddress() bool`

HasIpAddress returns a boolean if a field has been set.

### GetTransactionDate

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetTransactionDate() string`

GetTransactionDate returns the TransactionDate field if non-nil, zero value otherwise.

### GetTransactionDateOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetTransactionDateOk() (*string, bool)`

GetTransactionDateOk returns a tuple with the TransactionDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionDate

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetTransactionDate(v string)`

SetTransactionDate sets TransactionDate field to given value.

### HasTransactionDate

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasTransactionDate() bool`

HasTransactionDate returns a boolean if a field has been set.

### GetOperationType

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetOperationType() string`

GetOperationType returns the OperationType field if non-nil, zero value otherwise.

### GetOperationTypeOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetOperationTypeOk() (*string, bool)`

GetOperationTypeOk returns a tuple with the OperationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperationType

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetOperationType(v string)`

SetOperationType sets OperationType field to given value.

### HasOperationType

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasOperationType() bool`

HasOperationType returns a boolean if a field has been set.

### GetChannelType

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetChannelType() string`

GetChannelType returns the ChannelType field if non-nil, zero value otherwise.

### GetChannelTypeOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetChannelTypeOk() (*string, bool)`

GetChannelTypeOk returns a tuple with the ChannelType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelType

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetChannelType(v string)`

SetChannelType sets ChannelType field to given value.

### HasChannelType

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasChannelType() bool`

HasChannelType returns a boolean if a field has been set.

### GetProcessMethod

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetProcessMethod() string`

GetProcessMethod returns the ProcessMethod field if non-nil, zero value otherwise.

### GetProcessMethodOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetProcessMethodOk() (*string, bool)`

GetProcessMethodOk returns a tuple with the ProcessMethod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessMethod

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetProcessMethod(v string)`

SetProcessMethod sets ProcessMethod field to given value.

### HasProcessMethod

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasProcessMethod() bool`

HasProcessMethod returns a boolean if a field has been set.

### GetIsDebit

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetIsDebit() bool`

GetIsDebit returns the IsDebit field if non-nil, zero value otherwise.

### GetIsDebitOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetIsDebitOk() (*bool, bool)`

GetIsDebitOk returns a tuple with the IsDebit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDebit

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetIsDebit(v bool)`

SetIsDebit sets IsDebit field to given value.

### HasIsDebit

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasIsDebit() bool`

HasIsDebit returns a boolean if a field has been set.

### GetReferenceTransactionId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetReferenceTransactionId() string`

GetReferenceTransactionId returns the ReferenceTransactionId field if non-nil, zero value otherwise.

### GetReferenceTransactionIdOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetReferenceTransactionIdOk() (*string, bool)`

GetReferenceTransactionIdOk returns a tuple with the ReferenceTransactionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferenceTransactionId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetReferenceTransactionId(v string)`

SetReferenceTransactionId sets ReferenceTransactionId field to given value.

### HasReferenceTransactionId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasReferenceTransactionId() bool`

HasReferenceTransactionId returns a boolean if a field has been set.

### GetReferenceCustomerId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetReferenceCustomerId() int32`

GetReferenceCustomerId returns the ReferenceCustomerId field if non-nil, zero value otherwise.

### GetReferenceCustomerIdOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetReferenceCustomerIdOk() (*int32, bool)`

GetReferenceCustomerIdOk returns a tuple with the ReferenceCustomerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferenceCustomerId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetReferenceCustomerId(v int32)`

SetReferenceCustomerId sets ReferenceCustomerId field to given value.

### HasReferenceCustomerId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasReferenceCustomerId() bool`

HasReferenceCustomerId returns a boolean if a field has been set.

### GetMaskedReferenceCustomerId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetMaskedReferenceCustomerId() string`

GetMaskedReferenceCustomerId returns the MaskedReferenceCustomerId field if non-nil, zero value otherwise.

### GetMaskedReferenceCustomerIdOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetMaskedReferenceCustomerIdOk() (*string, bool)`

GetMaskedReferenceCustomerIdOk returns a tuple with the MaskedReferenceCustomerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaskedReferenceCustomerId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetMaskedReferenceCustomerId(v string)`

SetMaskedReferenceCustomerId sets MaskedReferenceCustomerId field to given value.

### HasMaskedReferenceCustomerId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasMaskedReferenceCustomerId() bool`

HasMaskedReferenceCustomerId returns a boolean if a field has been set.

### GetCustomerAccountId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetCustomerAccountId() int32`

GetCustomerAccountId returns the CustomerAccountId field if non-nil, zero value otherwise.

### GetCustomerAccountIdOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetCustomerAccountIdOk() (*int32, bool)`

GetCustomerAccountIdOk returns a tuple with the CustomerAccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerAccountId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetCustomerAccountId(v int32)`

SetCustomerAccountId sets CustomerAccountId field to given value.

### HasCustomerAccountId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasCustomerAccountId() bool`

HasCustomerAccountId returns a boolean if a field has been set.

### GetMaskedCustomerAccountId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetMaskedCustomerAccountId() string`

GetMaskedCustomerAccountId returns the MaskedCustomerAccountId field if non-nil, zero value otherwise.

### GetMaskedCustomerAccountIdOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetMaskedCustomerAccountIdOk() (*string, bool)`

GetMaskedCustomerAccountIdOk returns a tuple with the MaskedCustomerAccountId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaskedCustomerAccountId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetMaskedCustomerAccountId(v string)`

SetMaskedCustomerAccountId sets MaskedCustomerAccountId field to given value.

### HasMaskedCustomerAccountId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasMaskedCustomerAccountId() bool`

HasMaskedCustomerAccountId returns a boolean if a field has been set.

### GetRecurringId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetRecurringId() int32`

GetRecurringId returns the RecurringId field if non-nil, zero value otherwise.

### GetRecurringIdOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetRecurringIdOk() (*int32, bool)`

GetRecurringIdOk returns a tuple with the RecurringId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecurringId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetRecurringId(v int32)`

SetRecurringId sets RecurringId field to given value.

### HasRecurringId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasRecurringId() bool`

HasRecurringId returns a boolean if a field has been set.

### GetMaskedRecurringId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetMaskedRecurringId() string`

GetMaskedRecurringId returns the MaskedRecurringId field if non-nil, zero value otherwise.

### GetMaskedRecurringIdOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetMaskedRecurringIdOk() (*string, bool)`

GetMaskedRecurringIdOk returns a tuple with the MaskedRecurringId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaskedRecurringId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetMaskedRecurringId(v string)`

SetMaskedRecurringId sets MaskedRecurringId field to given value.

### HasMaskedRecurringId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasMaskedRecurringId() bool`

HasMaskedRecurringId returns a boolean if a field has been set.

### GetBatchId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetBatchId() int32`

GetBatchId returns the BatchId field if non-nil, zero value otherwise.

### GetBatchIdOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetBatchIdOk() (*int32, bool)`

GetBatchIdOk returns a tuple with the BatchId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatchId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetBatchId(v int32)`

SetBatchId sets BatchId field to given value.

### HasBatchId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasBatchId() bool`

HasBatchId returns a boolean if a field has been set.

### GetTransactionStatus

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetTransactionStatus() string`

GetTransactionStatus returns the TransactionStatus field if non-nil, zero value otherwise.

### GetTransactionStatusOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetTransactionStatusOk() (*string, bool)`

GetTransactionStatusOk returns a tuple with the TransactionStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionStatus

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetTransactionStatus(v string)`

SetTransactionStatus sets TransactionStatus field to given value.

### HasTransactionStatus

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasTransactionStatus() bool`

HasTransactionStatus returns a boolean if a field has been set.

### GetSettlementDate

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetSettlementDate() string`

GetSettlementDate returns the SettlementDate field if non-nil, zero value otherwise.

### GetSettlementDateOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetSettlementDateOk() (*string, bool)`

GetSettlementDateOk returns a tuple with the SettlementDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSettlementDate

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetSettlementDate(v string)`

SetSettlementDate sets SettlementDate field to given value.

### HasSettlementDate

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasSettlementDate() bool`

HasSettlementDate returns a boolean if a field has been set.

### GetAuthCode

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetAuthCode() string`

GetAuthCode returns the AuthCode field if non-nil, zero value otherwise.

### GetAuthCodeOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetAuthCodeOk() (*string, bool)`

GetAuthCodeOk returns a tuple with the AuthCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthCode

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetAuthCode(v string)`

SetAuthCode sets AuthCode field to given value.

### HasAuthCode

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasAuthCode() bool`

HasAuthCode returns a boolean if a field has been set.

### GetCardNumber

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetCardNumber() string`

GetCardNumber returns the CardNumber field if non-nil, zero value otherwise.

### GetCardNumberOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetCardNumberOk() (*string, bool)`

GetCardNumberOk returns a tuple with the CardNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCardNumber

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetCardNumber(v string)`

SetCardNumber sets CardNumber field to given value.

### HasCardNumber

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasCardNumber() bool`

HasCardNumber returns a boolean if a field has been set.

### GetAccountNumber

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetAccountNumber() string`

GetAccountNumber returns the AccountNumber field if non-nil, zero value otherwise.

### GetAccountNumberOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetAccountNumberOk() (*string, bool)`

GetAccountNumberOk returns a tuple with the AccountNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountNumber

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetAccountNumber(v string)`

SetAccountNumber sets AccountNumber field to given value.

### HasAccountNumber

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasAccountNumber() bool`

HasAccountNumber returns a boolean if a field has been set.

### GetBinNumber

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetBinNumber() string`

GetBinNumber returns the BinNumber field if non-nil, zero value otherwise.

### GetBinNumberOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetBinNumberOk() (*string, bool)`

GetBinNumberOk returns a tuple with the BinNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBinNumber

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetBinNumber(v string)`

SetBinNumber sets BinNumber field to given value.

### HasBinNumber

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasBinNumber() bool`

HasBinNumber returns a boolean if a field has been set.

### GetChequeNumber

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetChequeNumber() string`

GetChequeNumber returns the ChequeNumber field if non-nil, zero value otherwise.

### GetChequeNumberOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetChequeNumberOk() (*string, bool)`

GetChequeNumberOk returns a tuple with the ChequeNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChequeNumber

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetChequeNumber(v string)`

SetChequeNumber sets ChequeNumber field to given value.

### HasChequeNumber

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasChequeNumber() bool`

HasChequeNumber returns a boolean if a field has been set.

### GetRoutingNumber

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetRoutingNumber() string`

GetRoutingNumber returns the RoutingNumber field if non-nil, zero value otherwise.

### GetRoutingNumberOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetRoutingNumberOk() (*string, bool)`

GetRoutingNumberOk returns a tuple with the RoutingNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoutingNumber

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetRoutingNumber(v string)`

SetRoutingNumber sets RoutingNumber field to given value.

### HasRoutingNumber

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasRoutingNumber() bool`

HasRoutingNumber returns a boolean if a field has been set.

### GetNameOnCheckOrCard

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetNameOnCheckOrCard() string`

GetNameOnCheckOrCard returns the NameOnCheckOrCard field if non-nil, zero value otherwise.

### GetNameOnCheckOrCardOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetNameOnCheckOrCardOk() (*string, bool)`

GetNameOnCheckOrCardOk returns a tuple with the NameOnCheckOrCard field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNameOnCheckOrCard

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetNameOnCheckOrCard(v string)`

SetNameOnCheckOrCard sets NameOnCheckOrCard field to given value.

### HasNameOnCheckOrCard

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasNameOnCheckOrCard() bool`

HasNameOnCheckOrCard returns a boolean if a field has been set.

### GetAccountHolderName

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetAccountHolderName() string`

GetAccountHolderName returns the AccountHolderName field if non-nil, zero value otherwise.

### GetAccountHolderNameOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetAccountHolderNameOk() (*string, bool)`

GetAccountHolderNameOk returns a tuple with the AccountHolderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountHolderName

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetAccountHolderName(v string)`

SetAccountHolderName sets AccountHolderName field to given value.

### HasAccountHolderName

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasAccountHolderName() bool`

HasAccountHolderName returns a boolean if a field has been set.

### GetAccountCategory

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetAccountCategory() string`

GetAccountCategory returns the AccountCategory field if non-nil, zero value otherwise.

### GetAccountCategoryOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetAccountCategoryOk() (*string, bool)`

GetAccountCategoryOk returns a tuple with the AccountCategory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountCategory

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetAccountCategory(v string)`

SetAccountCategory sets AccountCategory field to given value.

### HasAccountCategory

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasAccountCategory() bool`

HasAccountCategory returns a boolean if a field has been set.

### GetTrainingMode

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetTrainingMode() bool`

GetTrainingMode returns the TrainingMode field if non-nil, zero value otherwise.

### GetTrainingModeOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetTrainingModeOk() (*bool, bool)`

GetTrainingModeOk returns a tuple with the TrainingMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrainingMode

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetTrainingMode(v bool)`

SetTrainingMode sets TrainingMode field to given value.

### HasTrainingMode

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasTrainingMode() bool`

HasTrainingMode returns a boolean if a field has been set.

### GetAmount

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetAmount() float32`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetAmountOk() (*float32, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetAmount(v float32)`

SetAmount sets Amount field to given value.

### HasAmount

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasAmount() bool`

HasAmount returns a boolean if a field has been set.

### GetTipAmount

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetTipAmount() float32`

GetTipAmount returns the TipAmount field if non-nil, zero value otherwise.

### GetTipAmountOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetTipAmountOk() (*float32, bool)`

GetTipAmountOk returns a tuple with the TipAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTipAmount

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetTipAmount(v float32)`

SetTipAmount sets TipAmount field to given value.

### HasTipAmount

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasTipAmount() bool`

HasTipAmount returns a boolean if a field has been set.

### GetConvenienceAmount

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetConvenienceAmount() float32`

GetConvenienceAmount returns the ConvenienceAmount field if non-nil, zero value otherwise.

### GetConvenienceAmountOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetConvenienceAmountOk() (*float32, bool)`

GetConvenienceAmountOk returns a tuple with the ConvenienceAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConvenienceAmount

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetConvenienceAmount(v float32)`

SetConvenienceAmount sets ConvenienceAmount field to given value.

### HasConvenienceAmount

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasConvenienceAmount() bool`

HasConvenienceAmount returns a boolean if a field has been set.

### GetCaptureAmount

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetCaptureAmount() float32`

GetCaptureAmount returns the CaptureAmount field if non-nil, zero value otherwise.

### GetCaptureAmountOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetCaptureAmountOk() (*float32, bool)`

GetCaptureAmountOk returns a tuple with the CaptureAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCaptureAmount

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetCaptureAmount(v float32)`

SetCaptureAmount sets CaptureAmount field to given value.

### HasCaptureAmount

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasCaptureAmount() bool`

HasCaptureAmount returns a boolean if a field has been set.

### GetTaxPercent

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetTaxPercent() float32`

GetTaxPercent returns the TaxPercent field if non-nil, zero value otherwise.

### GetTaxPercentOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetTaxPercentOk() (*float32, bool)`

GetTaxPercentOk returns a tuple with the TaxPercent field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaxPercent

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetTaxPercent(v float32)`

SetTaxPercent sets TaxPercent field to given value.

### HasTaxPercent

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasTaxPercent() bool`

HasTaxPercent returns a boolean if a field has been set.

### GetTaxAmount

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetTaxAmount() float32`

GetTaxAmount returns the TaxAmount field if non-nil, zero value otherwise.

### GetTaxAmountOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetTaxAmountOk() (*float32, bool)`

GetTaxAmountOk returns a tuple with the TaxAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTaxAmount

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetTaxAmount(v float32)`

SetTaxAmount sets TaxAmount field to given value.

### HasTaxAmount

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasTaxAmount() bool`

HasTaxAmount returns a boolean if a field has been set.

### GetCardType

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetCardType() string`

GetCardType returns the CardType field if non-nil, zero value otherwise.

### GetCardTypeOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetCardTypeOk() (*string, bool)`

GetCardTypeOk returns a tuple with the CardType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCardType

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetCardType(v string)`

SetCardType sets CardType field to given value.

### HasCardType

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasCardType() bool`

HasCardType returns a boolean if a field has been set.

### GetCreatedOn

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetCreatedOn() string`

GetCreatedOn returns the CreatedOn field if non-nil, zero value otherwise.

### GetCreatedOnOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetCreatedOnOk() (*string, bool)`

GetCreatedOnOk returns a tuple with the CreatedOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedOn

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetCreatedOn(v string)`

SetCreatedOn sets CreatedOn field to given value.

### HasCreatedOn

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasCreatedOn() bool`

HasCreatedOn returns a boolean if a field has been set.

### GetCreatedBy

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.

### GetModifiedOn

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetModifiedOn() string`

GetModifiedOn returns the ModifiedOn field if non-nil, zero value otherwise.

### GetModifiedOnOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetModifiedOnOk() (*string, bool)`

GetModifiedOnOk returns a tuple with the ModifiedOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedOn

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetModifiedOn(v string)`

SetModifiedOn sets ModifiedOn field to given value.

### HasModifiedOn

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasModifiedOn() bool`

HasModifiedOn returns a boolean if a field has been set.

### GetModifiedBy

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetModifiedBy() string`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetModifiedByOk() (*string, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetModifiedBy(v string)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.

### GetCustomerName

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetCustomerName() string`

GetCustomerName returns the CustomerName field if non-nil, zero value otherwise.

### GetCustomerNameOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetCustomerNameOk() (*string, bool)`

GetCustomerNameOk returns a tuple with the CustomerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerName

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetCustomerName(v string)`

SetCustomerName sets CustomerName field to given value.

### HasCustomerName

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasCustomerName() bool`

HasCustomerName returns a boolean if a field has been set.

### GetPartnerId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetPartnerId() int32`

GetPartnerId returns the PartnerId field if non-nil, zero value otherwise.

### GetPartnerIdOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetPartnerIdOk() (*int32, bool)`

GetPartnerIdOk returns a tuple with the PartnerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetPartnerId(v int32)`

SetPartnerId sets PartnerId field to given value.

### HasPartnerId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasPartnerId() bool`

HasPartnerId returns a boolean if a field has been set.

### GetMaskedPartnerId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetMaskedPartnerId() string`

GetMaskedPartnerId returns the MaskedPartnerId field if non-nil, zero value otherwise.

### GetMaskedPartnerIdOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetMaskedPartnerIdOk() (*string, bool)`

GetMaskedPartnerIdOk returns a tuple with the MaskedPartnerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaskedPartnerId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetMaskedPartnerId(v string)`

SetMaskedPartnerId sets MaskedPartnerId field to given value.

### HasMaskedPartnerId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasMaskedPartnerId() bool`

HasMaskedPartnerId returns a boolean if a field has been set.

### GetPartnerName

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetPartnerName() string`

GetPartnerName returns the PartnerName field if non-nil, zero value otherwise.

### GetPartnerNameOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetPartnerNameOk() (*string, bool)`

GetPartnerNameOk returns a tuple with the PartnerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerName

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetPartnerName(v string)`

SetPartnerName sets PartnerName field to given value.

### HasPartnerName

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasPartnerName() bool`

HasPartnerName returns a boolean if a field has been set.

### GetOrderId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetOrderId() int32`

GetOrderId returns the OrderId field if non-nil, zero value otherwise.

### GetOrderIdOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetOrderIdOk() (*int32, bool)`

GetOrderIdOk returns a tuple with the OrderId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrderId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetOrderId(v int32)`

SetOrderId sets OrderId field to given value.

### HasOrderId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasOrderId() bool`

HasOrderId returns a boolean if a field has been set.

### GetMaskedOrderId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetMaskedOrderId() string`

GetMaskedOrderId returns the MaskedOrderId field if non-nil, zero value otherwise.

### GetMaskedOrderIdOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetMaskedOrderIdOk() (*string, bool)`

GetMaskedOrderIdOk returns a tuple with the MaskedOrderId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaskedOrderId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetMaskedOrderId(v string)`

SetMaskedOrderId sets MaskedOrderId field to given value.

### HasMaskedOrderId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasMaskedOrderId() bool`

HasMaskedOrderId returns a boolean if a field has been set.

### GetInvoiceId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetInvoiceId() int32`

GetInvoiceId returns the InvoiceId field if non-nil, zero value otherwise.

### GetInvoiceIdOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetInvoiceIdOk() (*int32, bool)`

GetInvoiceIdOk returns a tuple with the InvoiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvoiceId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetInvoiceId(v int32)`

SetInvoiceId sets InvoiceId field to given value.

### HasInvoiceId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasInvoiceId() bool`

HasInvoiceId returns a boolean if a field has been set.

### GetMaskedInvoiceId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetMaskedInvoiceId() string`

GetMaskedInvoiceId returns the MaskedInvoiceId field if non-nil, zero value otherwise.

### GetMaskedInvoiceIdOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetMaskedInvoiceIdOk() (*string, bool)`

GetMaskedInvoiceIdOk returns a tuple with the MaskedInvoiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaskedInvoiceId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetMaskedInvoiceId(v string)`

SetMaskedInvoiceId sets MaskedInvoiceId field to given value.

### HasMaskedInvoiceId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasMaskedInvoiceId() bool`

HasMaskedInvoiceId returns a boolean if a field has been set.

### GetPaymentLinkId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetPaymentLinkId() int32`

GetPaymentLinkId returns the PaymentLinkId field if non-nil, zero value otherwise.

### GetPaymentLinkIdOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetPaymentLinkIdOk() (*int32, bool)`

GetPaymentLinkIdOk returns a tuple with the PaymentLinkId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentLinkId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetPaymentLinkId(v int32)`

SetPaymentLinkId sets PaymentLinkId field to given value.

### HasPaymentLinkId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasPaymentLinkId() bool`

HasPaymentLinkId returns a boolean if a field has been set.

### GetMaskedPaymentLinkId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetMaskedPaymentLinkId() string`

GetMaskedPaymentLinkId returns the MaskedPaymentLinkId field if non-nil, zero value otherwise.

### GetMaskedPaymentLinkIdOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetMaskedPaymentLinkIdOk() (*string, bool)`

GetMaskedPaymentLinkIdOk returns a tuple with the MaskedPaymentLinkId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaskedPaymentLinkId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetMaskedPaymentLinkId(v string)`

SetMaskedPaymentLinkId sets MaskedPaymentLinkId field to given value.

### HasMaskedPaymentLinkId

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasMaskedPaymentLinkId() bool`

HasMaskedPaymentLinkId returns a boolean if a field has been set.

### GetReferenceNo

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetReferenceNo() string`

GetReferenceNo returns the ReferenceNo field if non-nil, zero value otherwise.

### GetReferenceNoOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetReferenceNoOk() (*string, bool)`

GetReferenceNoOk returns a tuple with the ReferenceNo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferenceNo

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetReferenceNo(v string)`

SetReferenceNo sets ReferenceNo field to given value.

### HasReferenceNo

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasReferenceNo() bool`

HasReferenceNo returns a boolean if a field has been set.

### GetProcessorName

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetProcessorName() string`

GetProcessorName returns the ProcessorName field if non-nil, zero value otherwise.

### GetProcessorNameOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetProcessorNameOk() (*string, bool)`

GetProcessorNameOk returns a tuple with the ProcessorName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessorName

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetProcessorName(v string)`

SetProcessorName sets ProcessorName field to given value.

### HasProcessorName

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasProcessorName() bool`

HasProcessorName returns a boolean if a field has been set.

### GetProcessorDisplayName

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetProcessorDisplayName() string`

GetProcessorDisplayName returns the ProcessorDisplayName field if non-nil, zero value otherwise.

### GetProcessorDisplayNameOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetProcessorDisplayNameOk() (*string, bool)`

GetProcessorDisplayNameOk returns a tuple with the ProcessorDisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessorDisplayName

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetProcessorDisplayName(v string)`

SetProcessorDisplayName sets ProcessorDisplayName field to given value.

### HasProcessorDisplayName

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasProcessorDisplayName() bool`

HasProcessorDisplayName returns a boolean if a field has been set.

### GetProcessorCode

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetProcessorCode() string`

GetProcessorCode returns the ProcessorCode field if non-nil, zero value otherwise.

### GetProcessorCodeOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetProcessorCodeOk() (*string, bool)`

GetProcessorCodeOk returns a tuple with the ProcessorCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessorCode

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetProcessorCode(v string)`

SetProcessorCode sets ProcessorCode field to given value.

### HasProcessorCode

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasProcessorCode() bool`

HasProcessorCode returns a boolean if a field has been set.

### GetVerification2Code

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetVerification2Code() string`

GetVerification2Code returns the Verification2Code field if non-nil, zero value otherwise.

### GetVerification2CodeOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetVerification2CodeOk() (*string, bool)`

GetVerification2CodeOk returns a tuple with the Verification2Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerification2Code

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetVerification2Code(v string)`

SetVerification2Code sets Verification2Code field to given value.

### HasVerification2Code

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasVerification2Code() bool`

HasVerification2Code returns a boolean if a field has been set.

### GetTransactionOrigin

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetTransactionOrigin() string`

GetTransactionOrigin returns the TransactionOrigin field if non-nil, zero value otherwise.

### GetTransactionOriginOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetTransactionOriginOk() (*string, bool)`

GetTransactionOriginOk returns a tuple with the TransactionOrigin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionOrigin

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetTransactionOrigin(v string)`

SetTransactionOrigin sets TransactionOrigin field to given value.

### HasTransactionOrigin

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasTransactionOrigin() bool`

HasTransactionOrigin returns a boolean if a field has been set.

### GetPreviousTransactionStatus

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetPreviousTransactionStatus() string`

GetPreviousTransactionStatus returns the PreviousTransactionStatus field if non-nil, zero value otherwise.

### GetPreviousTransactionStatusOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetPreviousTransactionStatusOk() (*string, bool)`

GetPreviousTransactionStatusOk returns a tuple with the PreviousTransactionStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreviousTransactionStatus

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetPreviousTransactionStatus(v string)`

SetPreviousTransactionStatus sets PreviousTransactionStatus field to given value.

### HasPreviousTransactionStatus

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasPreviousTransactionStatus() bool`

HasPreviousTransactionStatus returns a boolean if a field has been set.

### GetTraceNumber

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetTraceNumber() string`

GetTraceNumber returns the TraceNumber field if non-nil, zero value otherwise.

### GetTraceNumberOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetTraceNumberOk() (*string, bool)`

GetTraceNumberOk returns a tuple with the TraceNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTraceNumber

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetTraceNumber(v string)`

SetTraceNumber sets TraceNumber field to given value.

### HasTraceNumber

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasTraceNumber() bool`

HasTraceNumber returns a boolean if a field has been set.

### GetMerchantReference

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetMerchantReference() string`

GetMerchantReference returns the MerchantReference field if non-nil, zero value otherwise.

### GetMerchantReferenceOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetMerchantReferenceOk() (*string, bool)`

GetMerchantReferenceOk returns a tuple with the MerchantReference field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMerchantReference

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetMerchantReference(v string)`

SetMerchantReference sets MerchantReference field to given value.

### HasMerchantReference

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasMerchantReference() bool`

HasMerchantReference returns a boolean if a field has been set.

### GetAdditionaFields

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetAdditionaFields() string`

GetAdditionaFields returns the AdditionaFields field if non-nil, zero value otherwise.

### GetAdditionaFieldsOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetAdditionaFieldsOk() (*string, bool)`

GetAdditionaFieldsOk returns a tuple with the AdditionaFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdditionaFields

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetAdditionaFields(v string)`

SetAdditionaFields sets AdditionaFields field to given value.

### HasAdditionaFields

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasAdditionaFields() bool`

HasAdditionaFields returns a boolean if a field has been set.

### GetAdjustmentValue

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetAdjustmentValue() float32`

GetAdjustmentValue returns the AdjustmentValue field if non-nil, zero value otherwise.

### GetAdjustmentValueOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetAdjustmentValueOk() (*float32, bool)`

GetAdjustmentValueOk returns a tuple with the AdjustmentValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdjustmentValue

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetAdjustmentValue(v float32)`

SetAdjustmentValue sets AdjustmentValue field to given value.

### HasAdjustmentValue

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasAdjustmentValue() bool`

HasAdjustmentValue returns a boolean if a field has been set.

### GetAdjustmentFixedValue

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetAdjustmentFixedValue() float32`

GetAdjustmentFixedValue returns the AdjustmentFixedValue field if non-nil, zero value otherwise.

### GetAdjustmentFixedValueOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetAdjustmentFixedValueOk() (*float32, bool)`

GetAdjustmentFixedValueOk returns a tuple with the AdjustmentFixedValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdjustmentFixedValue

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetAdjustmentFixedValue(v float32)`

SetAdjustmentFixedValue sets AdjustmentFixedValue field to given value.

### HasAdjustmentFixedValue

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasAdjustmentFixedValue() bool`

HasAdjustmentFixedValue returns a boolean if a field has been set.

### GetAdjustmentAmount

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetAdjustmentAmount() float32`

GetAdjustmentAmount returns the AdjustmentAmount field if non-nil, zero value otherwise.

### GetAdjustmentAmountOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetAdjustmentAmountOk() (*float32, bool)`

GetAdjustmentAmountOk returns a tuple with the AdjustmentAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdjustmentAmount

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetAdjustmentAmount(v float32)`

SetAdjustmentAmount sets AdjustmentAmount field to given value.

### HasAdjustmentAmount

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasAdjustmentAmount() bool`

HasAdjustmentAmount returns a boolean if a field has been set.

### GetAdjustmentDisplayName

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetAdjustmentDisplayName() string`

GetAdjustmentDisplayName returns the AdjustmentDisplayName field if non-nil, zero value otherwise.

### GetAdjustmentDisplayNameOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetAdjustmentDisplayNameOk() (*string, bool)`

GetAdjustmentDisplayNameOk returns a tuple with the AdjustmentDisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdjustmentDisplayName

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetAdjustmentDisplayName(v string)`

SetAdjustmentDisplayName sets AdjustmentDisplayName field to given value.

### HasAdjustmentDisplayName

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasAdjustmentDisplayName() bool`

HasAdjustmentDisplayName returns a boolean if a field has been set.

### GetAdjustmentDescriptorMessage

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetAdjustmentDescriptorMessage() string`

GetAdjustmentDescriptorMessage returns the AdjustmentDescriptorMessage field if non-nil, zero value otherwise.

### GetAdjustmentDescriptorMessageOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetAdjustmentDescriptorMessageOk() (*string, bool)`

GetAdjustmentDescriptorMessageOk returns a tuple with the AdjustmentDescriptorMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdjustmentDescriptorMessage

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetAdjustmentDescriptorMessage(v string)`

SetAdjustmentDescriptorMessage sets AdjustmentDescriptorMessage field to given value.

### HasAdjustmentDescriptorMessage

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasAdjustmentDescriptorMessage() bool`

HasAdjustmentDescriptorMessage returns a boolean if a field has been set.

### GetPaymentAdjustmentType

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetPaymentAdjustmentType() string`

GetPaymentAdjustmentType returns the PaymentAdjustmentType field if non-nil, zero value otherwise.

### GetPaymentAdjustmentTypeOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetPaymentAdjustmentTypeOk() (*string, bool)`

GetPaymentAdjustmentTypeOk returns a tuple with the PaymentAdjustmentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentAdjustmentType

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetPaymentAdjustmentType(v string)`

SetPaymentAdjustmentType sets PaymentAdjustmentType field to given value.

### HasPaymentAdjustmentType

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasPaymentAdjustmentType() bool`

HasPaymentAdjustmentType returns a boolean if a field has been set.

### GetCommissionType

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetCommissionType() string`

GetCommissionType returns the CommissionType field if non-nil, zero value otherwise.

### GetCommissionTypeOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetCommissionTypeOk() (*string, bool)`

GetCommissionTypeOk returns a tuple with the CommissionType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommissionType

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetCommissionType(v string)`

SetCommissionType sets CommissionType field to given value.

### HasCommissionType

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasCommissionType() bool`

HasCommissionType returns a boolean if a field has been set.

### GetCommissionValue

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetCommissionValue() float32`

GetCommissionValue returns the CommissionValue field if non-nil, zero value otherwise.

### GetCommissionValueOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetCommissionValueOk() (*float32, bool)`

GetCommissionValueOk returns a tuple with the CommissionValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommissionValue

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetCommissionValue(v float32)`

SetCommissionValue sets CommissionValue field to given value.

### HasCommissionValue

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasCommissionValue() bool`

HasCommissionValue returns a boolean if a field has been set.

### GetCommissionFixedValue

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetCommissionFixedValue() float32`

GetCommissionFixedValue returns the CommissionFixedValue field if non-nil, zero value otherwise.

### GetCommissionFixedValueOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetCommissionFixedValueOk() (*float32, bool)`

GetCommissionFixedValueOk returns a tuple with the CommissionFixedValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommissionFixedValue

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetCommissionFixedValue(v float32)`

SetCommissionFixedValue sets CommissionFixedValue field to given value.

### HasCommissionFixedValue

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasCommissionFixedValue() bool`

HasCommissionFixedValue returns a boolean if a field has been set.

### GetAccountToken

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetAccountToken() string`

GetAccountToken returns the AccountToken field if non-nil, zero value otherwise.

### GetAccountTokenOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetAccountTokenOk() (*string, bool)`

GetAccountTokenOk returns a tuple with the AccountToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountToken

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetAccountToken(v string)`

SetAccountToken sets AccountToken field to given value.

### HasAccountToken

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasAccountToken() bool`

HasAccountToken returns a boolean if a field has been set.

### GetPaymentType

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetPaymentType() string`

GetPaymentType returns the PaymentType field if non-nil, zero value otherwise.

### GetPaymentTypeOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetPaymentTypeOk() (*string, bool)`

GetPaymentTypeOk returns a tuple with the PaymentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentType

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetPaymentType(v string)`

SetPaymentType sets PaymentType field to given value.

### HasPaymentType

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasPaymentType() bool`

HasPaymentType returns a boolean if a field has been set.

### GetPaymentCategory

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetPaymentCategory() string`

GetPaymentCategory returns the PaymentCategory field if non-nil, zero value otherwise.

### GetPaymentCategoryOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetPaymentCategoryOk() (*string, bool)`

GetPaymentCategoryOk returns a tuple with the PaymentCategory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentCategory

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetPaymentCategory(v string)`

SetPaymentCategory sets PaymentCategory field to given value.

### HasPaymentCategory

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasPaymentCategory() bool`

HasPaymentCategory returns a boolean if a field has been set.

### GetRefundReason

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetRefundReason() string`

GetRefundReason returns the RefundReason field if non-nil, zero value otherwise.

### GetRefundReasonOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetRefundReasonOk() (*string, bool)`

GetRefundReasonOk returns a tuple with the RefundReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefundReason

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetRefundReason(v string)`

SetRefundReason sets RefundReason field to given value.

### HasRefundReason

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasRefundReason() bool`

HasRefundReason returns a boolean if a field has been set.

### GetRefundDetail

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetRefundDetail() string`

GetRefundDetail returns the RefundDetail field if non-nil, zero value otherwise.

### GetRefundDetailOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetRefundDetailOk() (*string, bool)`

GetRefundDetailOk returns a tuple with the RefundDetail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefundDetail

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetRefundDetail(v string)`

SetRefundDetail sets RefundDetail field to given value.

### HasRefundDetail

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasRefundDetail() bool`

HasRefundDetail returns a boolean if a field has been set.

### GetRefundType

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetRefundType() string`

GetRefundType returns the RefundType field if non-nil, zero value otherwise.

### GetRefundTypeOk

`func (o *TransactionDetailResponseRefundTransactionsDataInner) GetRefundTypeOk() (*string, bool)`

GetRefundTypeOk returns a tuple with the RefundType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefundType

`func (o *TransactionDetailResponseRefundTransactionsDataInner) SetRefundType(v string)`

SetRefundType sets RefundType field to given value.

### HasRefundType

`func (o *TransactionDetailResponseRefundTransactionsDataInner) HasRefundType() bool`

HasRefundType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



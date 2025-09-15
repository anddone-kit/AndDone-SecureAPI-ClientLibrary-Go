# MerchantTransactionEntityResponseDataInner

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**TransactionId** | Pointer to **string** |  | [optional] 
**MerchantId** | Pointer to **string** |  | [optional] 
**IpAddress** | Pointer to **string** |  | [optional] 
**TransactionDate** | Pointer to **string** |  | [optional] 
**OperationType** | Pointer to **string** |  | [optional] 
**ChannelType** | Pointer to **string** |  | [optional] 
**ProcessMethod** | Pointer to **string** |  | [optional] 
**IsDebit** | Pointer to **bool** |  | [optional] 
**ReferenceTransactionId** | Pointer to **string** |  | [optional] 
**ReferenceCustomerId** | Pointer to **string** |  | [optional] 
**RecurringId** | Pointer to **string** |  | [optional] 
**BatchId** | Pointer to **float32** |  | [optional] 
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
**ConvenienceAmount** | Pointer to **float32** |  | [optional] 
**CaptureAmount** | Pointer to **float32** |  | [optional] 
**CardType** | Pointer to **string** |  | [optional] 
**CreatedOn** | Pointer to **string** |  | [optional] 
**CreatedBy** | Pointer to **string** |  | [optional] 
**ModifiedOn** | Pointer to **string** |  | [optional] 
**ModifiedBy** | Pointer to **string** |  | [optional] 
**CustomerName** | Pointer to **string** |  | [optional] 
**PartnerId** | Pointer to **string** |  | [optional] 
**PartnerName** | Pointer to **string** |  | [optional] 
**OrderId** | Pointer to **string** |  | [optional] 
**InvoiceId** | Pointer to **string** |  | [optional] 
**PaymentLinkId** | Pointer to **string** |  | [optional] 
**ReferenceNo** | Pointer to **string** |  | [optional] 
**ProcessorName** | Pointer to **string** |  | [optional] 
**ProcessorDisplayName** | Pointer to **string** |  | [optional] 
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
**CommissionType** | Pointer to [**TransactionPaymentResponseAchTenderInfoCommissionType**](TransactionPaymentResponseAchTenderInfoCommissionType.md) |  | [optional] 
**CommissionValue** | Pointer to **float32** |  | [optional] 
**CommissionFixedValue** | Pointer to **float32** |  | [optional] 
**AccountToken** | Pointer to **string** |  | [optional] 
**PaymentType** | Pointer to **string** |  | [optional] 
**PaymentCategory** | Pointer to **string** |  | [optional] 
**RefundReason** | Pointer to **string** |  | [optional] 
**RefundDetail** | Pointer to **string** |  | [optional] 
**FullAccountNumber** | Pointer to **string** |  | [optional] 
**RefundType** | Pointer to **string** |  | [optional] 
**SuppressTechnologyFee** | Pointer to **bool** |  | [optional] 

## Methods

### NewMerchantTransactionEntityResponseDataInner

`func NewMerchantTransactionEntityResponseDataInner() *MerchantTransactionEntityResponseDataInner`

NewMerchantTransactionEntityResponseDataInner instantiates a new MerchantTransactionEntityResponseDataInner object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewMerchantTransactionEntityResponseDataInnerWithDefaults

`func NewMerchantTransactionEntityResponseDataInnerWithDefaults() *MerchantTransactionEntityResponseDataInner`

NewMerchantTransactionEntityResponseDataInnerWithDefaults instantiates a new MerchantTransactionEntityResponseDataInner object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetTransactionId

`func (o *MerchantTransactionEntityResponseDataInner) GetTransactionId() string`

GetTransactionId returns the TransactionId field if non-nil, zero value otherwise.

### GetTransactionIdOk

`func (o *MerchantTransactionEntityResponseDataInner) GetTransactionIdOk() (*string, bool)`

GetTransactionIdOk returns a tuple with the TransactionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionId

`func (o *MerchantTransactionEntityResponseDataInner) SetTransactionId(v string)`

SetTransactionId sets TransactionId field to given value.

### HasTransactionId

`func (o *MerchantTransactionEntityResponseDataInner) HasTransactionId() bool`

HasTransactionId returns a boolean if a field has been set.

### GetMerchantId

`func (o *MerchantTransactionEntityResponseDataInner) GetMerchantId() string`

GetMerchantId returns the MerchantId field if non-nil, zero value otherwise.

### GetMerchantIdOk

`func (o *MerchantTransactionEntityResponseDataInner) GetMerchantIdOk() (*string, bool)`

GetMerchantIdOk returns a tuple with the MerchantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMerchantId

`func (o *MerchantTransactionEntityResponseDataInner) SetMerchantId(v string)`

SetMerchantId sets MerchantId field to given value.

### HasMerchantId

`func (o *MerchantTransactionEntityResponseDataInner) HasMerchantId() bool`

HasMerchantId returns a boolean if a field has been set.

### GetIpAddress

`func (o *MerchantTransactionEntityResponseDataInner) GetIpAddress() string`

GetIpAddress returns the IpAddress field if non-nil, zero value otherwise.

### GetIpAddressOk

`func (o *MerchantTransactionEntityResponseDataInner) GetIpAddressOk() (*string, bool)`

GetIpAddressOk returns a tuple with the IpAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIpAddress

`func (o *MerchantTransactionEntityResponseDataInner) SetIpAddress(v string)`

SetIpAddress sets IpAddress field to given value.

### HasIpAddress

`func (o *MerchantTransactionEntityResponseDataInner) HasIpAddress() bool`

HasIpAddress returns a boolean if a field has been set.

### GetTransactionDate

`func (o *MerchantTransactionEntityResponseDataInner) GetTransactionDate() string`

GetTransactionDate returns the TransactionDate field if non-nil, zero value otherwise.

### GetTransactionDateOk

`func (o *MerchantTransactionEntityResponseDataInner) GetTransactionDateOk() (*string, bool)`

GetTransactionDateOk returns a tuple with the TransactionDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionDate

`func (o *MerchantTransactionEntityResponseDataInner) SetTransactionDate(v string)`

SetTransactionDate sets TransactionDate field to given value.

### HasTransactionDate

`func (o *MerchantTransactionEntityResponseDataInner) HasTransactionDate() bool`

HasTransactionDate returns a boolean if a field has been set.

### GetOperationType

`func (o *MerchantTransactionEntityResponseDataInner) GetOperationType() string`

GetOperationType returns the OperationType field if non-nil, zero value otherwise.

### GetOperationTypeOk

`func (o *MerchantTransactionEntityResponseDataInner) GetOperationTypeOk() (*string, bool)`

GetOperationTypeOk returns a tuple with the OperationType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOperationType

`func (o *MerchantTransactionEntityResponseDataInner) SetOperationType(v string)`

SetOperationType sets OperationType field to given value.

### HasOperationType

`func (o *MerchantTransactionEntityResponseDataInner) HasOperationType() bool`

HasOperationType returns a boolean if a field has been set.

### GetChannelType

`func (o *MerchantTransactionEntityResponseDataInner) GetChannelType() string`

GetChannelType returns the ChannelType field if non-nil, zero value otherwise.

### GetChannelTypeOk

`func (o *MerchantTransactionEntityResponseDataInner) GetChannelTypeOk() (*string, bool)`

GetChannelTypeOk returns a tuple with the ChannelType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelType

`func (o *MerchantTransactionEntityResponseDataInner) SetChannelType(v string)`

SetChannelType sets ChannelType field to given value.

### HasChannelType

`func (o *MerchantTransactionEntityResponseDataInner) HasChannelType() bool`

HasChannelType returns a boolean if a field has been set.

### GetProcessMethod

`func (o *MerchantTransactionEntityResponseDataInner) GetProcessMethod() string`

GetProcessMethod returns the ProcessMethod field if non-nil, zero value otherwise.

### GetProcessMethodOk

`func (o *MerchantTransactionEntityResponseDataInner) GetProcessMethodOk() (*string, bool)`

GetProcessMethodOk returns a tuple with the ProcessMethod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessMethod

`func (o *MerchantTransactionEntityResponseDataInner) SetProcessMethod(v string)`

SetProcessMethod sets ProcessMethod field to given value.

### HasProcessMethod

`func (o *MerchantTransactionEntityResponseDataInner) HasProcessMethod() bool`

HasProcessMethod returns a boolean if a field has been set.

### GetIsDebit

`func (o *MerchantTransactionEntityResponseDataInner) GetIsDebit() bool`

GetIsDebit returns the IsDebit field if non-nil, zero value otherwise.

### GetIsDebitOk

`func (o *MerchantTransactionEntityResponseDataInner) GetIsDebitOk() (*bool, bool)`

GetIsDebitOk returns a tuple with the IsDebit field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDebit

`func (o *MerchantTransactionEntityResponseDataInner) SetIsDebit(v bool)`

SetIsDebit sets IsDebit field to given value.

### HasIsDebit

`func (o *MerchantTransactionEntityResponseDataInner) HasIsDebit() bool`

HasIsDebit returns a boolean if a field has been set.

### GetReferenceTransactionId

`func (o *MerchantTransactionEntityResponseDataInner) GetReferenceTransactionId() string`

GetReferenceTransactionId returns the ReferenceTransactionId field if non-nil, zero value otherwise.

### GetReferenceTransactionIdOk

`func (o *MerchantTransactionEntityResponseDataInner) GetReferenceTransactionIdOk() (*string, bool)`

GetReferenceTransactionIdOk returns a tuple with the ReferenceTransactionId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferenceTransactionId

`func (o *MerchantTransactionEntityResponseDataInner) SetReferenceTransactionId(v string)`

SetReferenceTransactionId sets ReferenceTransactionId field to given value.

### HasReferenceTransactionId

`func (o *MerchantTransactionEntityResponseDataInner) HasReferenceTransactionId() bool`

HasReferenceTransactionId returns a boolean if a field has been set.

### GetReferenceCustomerId

`func (o *MerchantTransactionEntityResponseDataInner) GetReferenceCustomerId() string`

GetReferenceCustomerId returns the ReferenceCustomerId field if non-nil, zero value otherwise.

### GetReferenceCustomerIdOk

`func (o *MerchantTransactionEntityResponseDataInner) GetReferenceCustomerIdOk() (*string, bool)`

GetReferenceCustomerIdOk returns a tuple with the ReferenceCustomerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferenceCustomerId

`func (o *MerchantTransactionEntityResponseDataInner) SetReferenceCustomerId(v string)`

SetReferenceCustomerId sets ReferenceCustomerId field to given value.

### HasReferenceCustomerId

`func (o *MerchantTransactionEntityResponseDataInner) HasReferenceCustomerId() bool`

HasReferenceCustomerId returns a boolean if a field has been set.

### GetRecurringId

`func (o *MerchantTransactionEntityResponseDataInner) GetRecurringId() string`

GetRecurringId returns the RecurringId field if non-nil, zero value otherwise.

### GetRecurringIdOk

`func (o *MerchantTransactionEntityResponseDataInner) GetRecurringIdOk() (*string, bool)`

GetRecurringIdOk returns a tuple with the RecurringId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecurringId

`func (o *MerchantTransactionEntityResponseDataInner) SetRecurringId(v string)`

SetRecurringId sets RecurringId field to given value.

### HasRecurringId

`func (o *MerchantTransactionEntityResponseDataInner) HasRecurringId() bool`

HasRecurringId returns a boolean if a field has been set.

### GetBatchId

`func (o *MerchantTransactionEntityResponseDataInner) GetBatchId() float32`

GetBatchId returns the BatchId field if non-nil, zero value otherwise.

### GetBatchIdOk

`func (o *MerchantTransactionEntityResponseDataInner) GetBatchIdOk() (*float32, bool)`

GetBatchIdOk returns a tuple with the BatchId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatchId

`func (o *MerchantTransactionEntityResponseDataInner) SetBatchId(v float32)`

SetBatchId sets BatchId field to given value.

### HasBatchId

`func (o *MerchantTransactionEntityResponseDataInner) HasBatchId() bool`

HasBatchId returns a boolean if a field has been set.

### GetTransactionStatus

`func (o *MerchantTransactionEntityResponseDataInner) GetTransactionStatus() string`

GetTransactionStatus returns the TransactionStatus field if non-nil, zero value otherwise.

### GetTransactionStatusOk

`func (o *MerchantTransactionEntityResponseDataInner) GetTransactionStatusOk() (*string, bool)`

GetTransactionStatusOk returns a tuple with the TransactionStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionStatus

`func (o *MerchantTransactionEntityResponseDataInner) SetTransactionStatus(v string)`

SetTransactionStatus sets TransactionStatus field to given value.

### HasTransactionStatus

`func (o *MerchantTransactionEntityResponseDataInner) HasTransactionStatus() bool`

HasTransactionStatus returns a boolean if a field has been set.

### GetSettlementDate

`func (o *MerchantTransactionEntityResponseDataInner) GetSettlementDate() string`

GetSettlementDate returns the SettlementDate field if non-nil, zero value otherwise.

### GetSettlementDateOk

`func (o *MerchantTransactionEntityResponseDataInner) GetSettlementDateOk() (*string, bool)`

GetSettlementDateOk returns a tuple with the SettlementDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSettlementDate

`func (o *MerchantTransactionEntityResponseDataInner) SetSettlementDate(v string)`

SetSettlementDate sets SettlementDate field to given value.

### HasSettlementDate

`func (o *MerchantTransactionEntityResponseDataInner) HasSettlementDate() bool`

HasSettlementDate returns a boolean if a field has been set.

### GetAuthCode

`func (o *MerchantTransactionEntityResponseDataInner) GetAuthCode() string`

GetAuthCode returns the AuthCode field if non-nil, zero value otherwise.

### GetAuthCodeOk

`func (o *MerchantTransactionEntityResponseDataInner) GetAuthCodeOk() (*string, bool)`

GetAuthCodeOk returns a tuple with the AuthCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAuthCode

`func (o *MerchantTransactionEntityResponseDataInner) SetAuthCode(v string)`

SetAuthCode sets AuthCode field to given value.

### HasAuthCode

`func (o *MerchantTransactionEntityResponseDataInner) HasAuthCode() bool`

HasAuthCode returns a boolean if a field has been set.

### GetCardNumber

`func (o *MerchantTransactionEntityResponseDataInner) GetCardNumber() string`

GetCardNumber returns the CardNumber field if non-nil, zero value otherwise.

### GetCardNumberOk

`func (o *MerchantTransactionEntityResponseDataInner) GetCardNumberOk() (*string, bool)`

GetCardNumberOk returns a tuple with the CardNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCardNumber

`func (o *MerchantTransactionEntityResponseDataInner) SetCardNumber(v string)`

SetCardNumber sets CardNumber field to given value.

### HasCardNumber

`func (o *MerchantTransactionEntityResponseDataInner) HasCardNumber() bool`

HasCardNumber returns a boolean if a field has been set.

### GetAccountNumber

`func (o *MerchantTransactionEntityResponseDataInner) GetAccountNumber() string`

GetAccountNumber returns the AccountNumber field if non-nil, zero value otherwise.

### GetAccountNumberOk

`func (o *MerchantTransactionEntityResponseDataInner) GetAccountNumberOk() (*string, bool)`

GetAccountNumberOk returns a tuple with the AccountNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountNumber

`func (o *MerchantTransactionEntityResponseDataInner) SetAccountNumber(v string)`

SetAccountNumber sets AccountNumber field to given value.

### HasAccountNumber

`func (o *MerchantTransactionEntityResponseDataInner) HasAccountNumber() bool`

HasAccountNumber returns a boolean if a field has been set.

### GetBinNumber

`func (o *MerchantTransactionEntityResponseDataInner) GetBinNumber() string`

GetBinNumber returns the BinNumber field if non-nil, zero value otherwise.

### GetBinNumberOk

`func (o *MerchantTransactionEntityResponseDataInner) GetBinNumberOk() (*string, bool)`

GetBinNumberOk returns a tuple with the BinNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBinNumber

`func (o *MerchantTransactionEntityResponseDataInner) SetBinNumber(v string)`

SetBinNumber sets BinNumber field to given value.

### HasBinNumber

`func (o *MerchantTransactionEntityResponseDataInner) HasBinNumber() bool`

HasBinNumber returns a boolean if a field has been set.

### GetChequeNumber

`func (o *MerchantTransactionEntityResponseDataInner) GetChequeNumber() string`

GetChequeNumber returns the ChequeNumber field if non-nil, zero value otherwise.

### GetChequeNumberOk

`func (o *MerchantTransactionEntityResponseDataInner) GetChequeNumberOk() (*string, bool)`

GetChequeNumberOk returns a tuple with the ChequeNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChequeNumber

`func (o *MerchantTransactionEntityResponseDataInner) SetChequeNumber(v string)`

SetChequeNumber sets ChequeNumber field to given value.

### HasChequeNumber

`func (o *MerchantTransactionEntityResponseDataInner) HasChequeNumber() bool`

HasChequeNumber returns a boolean if a field has been set.

### GetRoutingNumber

`func (o *MerchantTransactionEntityResponseDataInner) GetRoutingNumber() string`

GetRoutingNumber returns the RoutingNumber field if non-nil, zero value otherwise.

### GetRoutingNumberOk

`func (o *MerchantTransactionEntityResponseDataInner) GetRoutingNumberOk() (*string, bool)`

GetRoutingNumberOk returns a tuple with the RoutingNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoutingNumber

`func (o *MerchantTransactionEntityResponseDataInner) SetRoutingNumber(v string)`

SetRoutingNumber sets RoutingNumber field to given value.

### HasRoutingNumber

`func (o *MerchantTransactionEntityResponseDataInner) HasRoutingNumber() bool`

HasRoutingNumber returns a boolean if a field has been set.

### GetNameOnCheckOrCard

`func (o *MerchantTransactionEntityResponseDataInner) GetNameOnCheckOrCard() string`

GetNameOnCheckOrCard returns the NameOnCheckOrCard field if non-nil, zero value otherwise.

### GetNameOnCheckOrCardOk

`func (o *MerchantTransactionEntityResponseDataInner) GetNameOnCheckOrCardOk() (*string, bool)`

GetNameOnCheckOrCardOk returns a tuple with the NameOnCheckOrCard field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNameOnCheckOrCard

`func (o *MerchantTransactionEntityResponseDataInner) SetNameOnCheckOrCard(v string)`

SetNameOnCheckOrCard sets NameOnCheckOrCard field to given value.

### HasNameOnCheckOrCard

`func (o *MerchantTransactionEntityResponseDataInner) HasNameOnCheckOrCard() bool`

HasNameOnCheckOrCard returns a boolean if a field has been set.

### GetAccountHolderName

`func (o *MerchantTransactionEntityResponseDataInner) GetAccountHolderName() string`

GetAccountHolderName returns the AccountHolderName field if non-nil, zero value otherwise.

### GetAccountHolderNameOk

`func (o *MerchantTransactionEntityResponseDataInner) GetAccountHolderNameOk() (*string, bool)`

GetAccountHolderNameOk returns a tuple with the AccountHolderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountHolderName

`func (o *MerchantTransactionEntityResponseDataInner) SetAccountHolderName(v string)`

SetAccountHolderName sets AccountHolderName field to given value.

### HasAccountHolderName

`func (o *MerchantTransactionEntityResponseDataInner) HasAccountHolderName() bool`

HasAccountHolderName returns a boolean if a field has been set.

### GetAccountCategory

`func (o *MerchantTransactionEntityResponseDataInner) GetAccountCategory() string`

GetAccountCategory returns the AccountCategory field if non-nil, zero value otherwise.

### GetAccountCategoryOk

`func (o *MerchantTransactionEntityResponseDataInner) GetAccountCategoryOk() (*string, bool)`

GetAccountCategoryOk returns a tuple with the AccountCategory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountCategory

`func (o *MerchantTransactionEntityResponseDataInner) SetAccountCategory(v string)`

SetAccountCategory sets AccountCategory field to given value.

### HasAccountCategory

`func (o *MerchantTransactionEntityResponseDataInner) HasAccountCategory() bool`

HasAccountCategory returns a boolean if a field has been set.

### GetTrainingMode

`func (o *MerchantTransactionEntityResponseDataInner) GetTrainingMode() bool`

GetTrainingMode returns the TrainingMode field if non-nil, zero value otherwise.

### GetTrainingModeOk

`func (o *MerchantTransactionEntityResponseDataInner) GetTrainingModeOk() (*bool, bool)`

GetTrainingModeOk returns a tuple with the TrainingMode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTrainingMode

`func (o *MerchantTransactionEntityResponseDataInner) SetTrainingMode(v bool)`

SetTrainingMode sets TrainingMode field to given value.

### HasTrainingMode

`func (o *MerchantTransactionEntityResponseDataInner) HasTrainingMode() bool`

HasTrainingMode returns a boolean if a field has been set.

### GetAmount

`func (o *MerchantTransactionEntityResponseDataInner) GetAmount() float32`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *MerchantTransactionEntityResponseDataInner) GetAmountOk() (*float32, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *MerchantTransactionEntityResponseDataInner) SetAmount(v float32)`

SetAmount sets Amount field to given value.

### HasAmount

`func (o *MerchantTransactionEntityResponseDataInner) HasAmount() bool`

HasAmount returns a boolean if a field has been set.

### GetConvenienceAmount

`func (o *MerchantTransactionEntityResponseDataInner) GetConvenienceAmount() float32`

GetConvenienceAmount returns the ConvenienceAmount field if non-nil, zero value otherwise.

### GetConvenienceAmountOk

`func (o *MerchantTransactionEntityResponseDataInner) GetConvenienceAmountOk() (*float32, bool)`

GetConvenienceAmountOk returns a tuple with the ConvenienceAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConvenienceAmount

`func (o *MerchantTransactionEntityResponseDataInner) SetConvenienceAmount(v float32)`

SetConvenienceAmount sets ConvenienceAmount field to given value.

### HasConvenienceAmount

`func (o *MerchantTransactionEntityResponseDataInner) HasConvenienceAmount() bool`

HasConvenienceAmount returns a boolean if a field has been set.

### GetCaptureAmount

`func (o *MerchantTransactionEntityResponseDataInner) GetCaptureAmount() float32`

GetCaptureAmount returns the CaptureAmount field if non-nil, zero value otherwise.

### GetCaptureAmountOk

`func (o *MerchantTransactionEntityResponseDataInner) GetCaptureAmountOk() (*float32, bool)`

GetCaptureAmountOk returns a tuple with the CaptureAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCaptureAmount

`func (o *MerchantTransactionEntityResponseDataInner) SetCaptureAmount(v float32)`

SetCaptureAmount sets CaptureAmount field to given value.

### HasCaptureAmount

`func (o *MerchantTransactionEntityResponseDataInner) HasCaptureAmount() bool`

HasCaptureAmount returns a boolean if a field has been set.

### GetCardType

`func (o *MerchantTransactionEntityResponseDataInner) GetCardType() string`

GetCardType returns the CardType field if non-nil, zero value otherwise.

### GetCardTypeOk

`func (o *MerchantTransactionEntityResponseDataInner) GetCardTypeOk() (*string, bool)`

GetCardTypeOk returns a tuple with the CardType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCardType

`func (o *MerchantTransactionEntityResponseDataInner) SetCardType(v string)`

SetCardType sets CardType field to given value.

### HasCardType

`func (o *MerchantTransactionEntityResponseDataInner) HasCardType() bool`

HasCardType returns a boolean if a field has been set.

### GetCreatedOn

`func (o *MerchantTransactionEntityResponseDataInner) GetCreatedOn() string`

GetCreatedOn returns the CreatedOn field if non-nil, zero value otherwise.

### GetCreatedOnOk

`func (o *MerchantTransactionEntityResponseDataInner) GetCreatedOnOk() (*string, bool)`

GetCreatedOnOk returns a tuple with the CreatedOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedOn

`func (o *MerchantTransactionEntityResponseDataInner) SetCreatedOn(v string)`

SetCreatedOn sets CreatedOn field to given value.

### HasCreatedOn

`func (o *MerchantTransactionEntityResponseDataInner) HasCreatedOn() bool`

HasCreatedOn returns a boolean if a field has been set.

### GetCreatedBy

`func (o *MerchantTransactionEntityResponseDataInner) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *MerchantTransactionEntityResponseDataInner) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *MerchantTransactionEntityResponseDataInner) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *MerchantTransactionEntityResponseDataInner) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.

### GetModifiedOn

`func (o *MerchantTransactionEntityResponseDataInner) GetModifiedOn() string`

GetModifiedOn returns the ModifiedOn field if non-nil, zero value otherwise.

### GetModifiedOnOk

`func (o *MerchantTransactionEntityResponseDataInner) GetModifiedOnOk() (*string, bool)`

GetModifiedOnOk returns a tuple with the ModifiedOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedOn

`func (o *MerchantTransactionEntityResponseDataInner) SetModifiedOn(v string)`

SetModifiedOn sets ModifiedOn field to given value.

### HasModifiedOn

`func (o *MerchantTransactionEntityResponseDataInner) HasModifiedOn() bool`

HasModifiedOn returns a boolean if a field has been set.

### GetModifiedBy

`func (o *MerchantTransactionEntityResponseDataInner) GetModifiedBy() string`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *MerchantTransactionEntityResponseDataInner) GetModifiedByOk() (*string, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *MerchantTransactionEntityResponseDataInner) SetModifiedBy(v string)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *MerchantTransactionEntityResponseDataInner) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.

### GetCustomerName

`func (o *MerchantTransactionEntityResponseDataInner) GetCustomerName() string`

GetCustomerName returns the CustomerName field if non-nil, zero value otherwise.

### GetCustomerNameOk

`func (o *MerchantTransactionEntityResponseDataInner) GetCustomerNameOk() (*string, bool)`

GetCustomerNameOk returns a tuple with the CustomerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCustomerName

`func (o *MerchantTransactionEntityResponseDataInner) SetCustomerName(v string)`

SetCustomerName sets CustomerName field to given value.

### HasCustomerName

`func (o *MerchantTransactionEntityResponseDataInner) HasCustomerName() bool`

HasCustomerName returns a boolean if a field has been set.

### GetPartnerId

`func (o *MerchantTransactionEntityResponseDataInner) GetPartnerId() string`

GetPartnerId returns the PartnerId field if non-nil, zero value otherwise.

### GetPartnerIdOk

`func (o *MerchantTransactionEntityResponseDataInner) GetPartnerIdOk() (*string, bool)`

GetPartnerIdOk returns a tuple with the PartnerId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerId

`func (o *MerchantTransactionEntityResponseDataInner) SetPartnerId(v string)`

SetPartnerId sets PartnerId field to given value.

### HasPartnerId

`func (o *MerchantTransactionEntityResponseDataInner) HasPartnerId() bool`

HasPartnerId returns a boolean if a field has been set.

### GetPartnerName

`func (o *MerchantTransactionEntityResponseDataInner) GetPartnerName() string`

GetPartnerName returns the PartnerName field if non-nil, zero value otherwise.

### GetPartnerNameOk

`func (o *MerchantTransactionEntityResponseDataInner) GetPartnerNameOk() (*string, bool)`

GetPartnerNameOk returns a tuple with the PartnerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPartnerName

`func (o *MerchantTransactionEntityResponseDataInner) SetPartnerName(v string)`

SetPartnerName sets PartnerName field to given value.

### HasPartnerName

`func (o *MerchantTransactionEntityResponseDataInner) HasPartnerName() bool`

HasPartnerName returns a boolean if a field has been set.

### GetOrderId

`func (o *MerchantTransactionEntityResponseDataInner) GetOrderId() string`

GetOrderId returns the OrderId field if non-nil, zero value otherwise.

### GetOrderIdOk

`func (o *MerchantTransactionEntityResponseDataInner) GetOrderIdOk() (*string, bool)`

GetOrderIdOk returns a tuple with the OrderId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetOrderId

`func (o *MerchantTransactionEntityResponseDataInner) SetOrderId(v string)`

SetOrderId sets OrderId field to given value.

### HasOrderId

`func (o *MerchantTransactionEntityResponseDataInner) HasOrderId() bool`

HasOrderId returns a boolean if a field has been set.

### GetInvoiceId

`func (o *MerchantTransactionEntityResponseDataInner) GetInvoiceId() string`

GetInvoiceId returns the InvoiceId field if non-nil, zero value otherwise.

### GetInvoiceIdOk

`func (o *MerchantTransactionEntityResponseDataInner) GetInvoiceIdOk() (*string, bool)`

GetInvoiceIdOk returns a tuple with the InvoiceId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInvoiceId

`func (o *MerchantTransactionEntityResponseDataInner) SetInvoiceId(v string)`

SetInvoiceId sets InvoiceId field to given value.

### HasInvoiceId

`func (o *MerchantTransactionEntityResponseDataInner) HasInvoiceId() bool`

HasInvoiceId returns a boolean if a field has been set.

### GetPaymentLinkId

`func (o *MerchantTransactionEntityResponseDataInner) GetPaymentLinkId() string`

GetPaymentLinkId returns the PaymentLinkId field if non-nil, zero value otherwise.

### GetPaymentLinkIdOk

`func (o *MerchantTransactionEntityResponseDataInner) GetPaymentLinkIdOk() (*string, bool)`

GetPaymentLinkIdOk returns a tuple with the PaymentLinkId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentLinkId

`func (o *MerchantTransactionEntityResponseDataInner) SetPaymentLinkId(v string)`

SetPaymentLinkId sets PaymentLinkId field to given value.

### HasPaymentLinkId

`func (o *MerchantTransactionEntityResponseDataInner) HasPaymentLinkId() bool`

HasPaymentLinkId returns a boolean if a field has been set.

### GetReferenceNo

`func (o *MerchantTransactionEntityResponseDataInner) GetReferenceNo() string`

GetReferenceNo returns the ReferenceNo field if non-nil, zero value otherwise.

### GetReferenceNoOk

`func (o *MerchantTransactionEntityResponseDataInner) GetReferenceNoOk() (*string, bool)`

GetReferenceNoOk returns a tuple with the ReferenceNo field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReferenceNo

`func (o *MerchantTransactionEntityResponseDataInner) SetReferenceNo(v string)`

SetReferenceNo sets ReferenceNo field to given value.

### HasReferenceNo

`func (o *MerchantTransactionEntityResponseDataInner) HasReferenceNo() bool`

HasReferenceNo returns a boolean if a field has been set.

### GetProcessorName

`func (o *MerchantTransactionEntityResponseDataInner) GetProcessorName() string`

GetProcessorName returns the ProcessorName field if non-nil, zero value otherwise.

### GetProcessorNameOk

`func (o *MerchantTransactionEntityResponseDataInner) GetProcessorNameOk() (*string, bool)`

GetProcessorNameOk returns a tuple with the ProcessorName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessorName

`func (o *MerchantTransactionEntityResponseDataInner) SetProcessorName(v string)`

SetProcessorName sets ProcessorName field to given value.

### HasProcessorName

`func (o *MerchantTransactionEntityResponseDataInner) HasProcessorName() bool`

HasProcessorName returns a boolean if a field has been set.

### GetProcessorDisplayName

`func (o *MerchantTransactionEntityResponseDataInner) GetProcessorDisplayName() string`

GetProcessorDisplayName returns the ProcessorDisplayName field if non-nil, zero value otherwise.

### GetProcessorDisplayNameOk

`func (o *MerchantTransactionEntityResponseDataInner) GetProcessorDisplayNameOk() (*string, bool)`

GetProcessorDisplayNameOk returns a tuple with the ProcessorDisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessorDisplayName

`func (o *MerchantTransactionEntityResponseDataInner) SetProcessorDisplayName(v string)`

SetProcessorDisplayName sets ProcessorDisplayName field to given value.

### HasProcessorDisplayName

`func (o *MerchantTransactionEntityResponseDataInner) HasProcessorDisplayName() bool`

HasProcessorDisplayName returns a boolean if a field has been set.

### GetVerification2Code

`func (o *MerchantTransactionEntityResponseDataInner) GetVerification2Code() string`

GetVerification2Code returns the Verification2Code field if non-nil, zero value otherwise.

### GetVerification2CodeOk

`func (o *MerchantTransactionEntityResponseDataInner) GetVerification2CodeOk() (*string, bool)`

GetVerification2CodeOk returns a tuple with the Verification2Code field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetVerification2Code

`func (o *MerchantTransactionEntityResponseDataInner) SetVerification2Code(v string)`

SetVerification2Code sets Verification2Code field to given value.

### HasVerification2Code

`func (o *MerchantTransactionEntityResponseDataInner) HasVerification2Code() bool`

HasVerification2Code returns a boolean if a field has been set.

### GetTransactionOrigin

`func (o *MerchantTransactionEntityResponseDataInner) GetTransactionOrigin() string`

GetTransactionOrigin returns the TransactionOrigin field if non-nil, zero value otherwise.

### GetTransactionOriginOk

`func (o *MerchantTransactionEntityResponseDataInner) GetTransactionOriginOk() (*string, bool)`

GetTransactionOriginOk returns a tuple with the TransactionOrigin field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTransactionOrigin

`func (o *MerchantTransactionEntityResponseDataInner) SetTransactionOrigin(v string)`

SetTransactionOrigin sets TransactionOrigin field to given value.

### HasTransactionOrigin

`func (o *MerchantTransactionEntityResponseDataInner) HasTransactionOrigin() bool`

HasTransactionOrigin returns a boolean if a field has been set.

### GetPreviousTransactionStatus

`func (o *MerchantTransactionEntityResponseDataInner) GetPreviousTransactionStatus() string`

GetPreviousTransactionStatus returns the PreviousTransactionStatus field if non-nil, zero value otherwise.

### GetPreviousTransactionStatusOk

`func (o *MerchantTransactionEntityResponseDataInner) GetPreviousTransactionStatusOk() (*string, bool)`

GetPreviousTransactionStatusOk returns a tuple with the PreviousTransactionStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreviousTransactionStatus

`func (o *MerchantTransactionEntityResponseDataInner) SetPreviousTransactionStatus(v string)`

SetPreviousTransactionStatus sets PreviousTransactionStatus field to given value.

### HasPreviousTransactionStatus

`func (o *MerchantTransactionEntityResponseDataInner) HasPreviousTransactionStatus() bool`

HasPreviousTransactionStatus returns a boolean if a field has been set.

### GetTraceNumber

`func (o *MerchantTransactionEntityResponseDataInner) GetTraceNumber() string`

GetTraceNumber returns the TraceNumber field if non-nil, zero value otherwise.

### GetTraceNumberOk

`func (o *MerchantTransactionEntityResponseDataInner) GetTraceNumberOk() (*string, bool)`

GetTraceNumberOk returns a tuple with the TraceNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTraceNumber

`func (o *MerchantTransactionEntityResponseDataInner) SetTraceNumber(v string)`

SetTraceNumber sets TraceNumber field to given value.

### HasTraceNumber

`func (o *MerchantTransactionEntityResponseDataInner) HasTraceNumber() bool`

HasTraceNumber returns a boolean if a field has been set.

### GetMerchantReference

`func (o *MerchantTransactionEntityResponseDataInner) GetMerchantReference() string`

GetMerchantReference returns the MerchantReference field if non-nil, zero value otherwise.

### GetMerchantReferenceOk

`func (o *MerchantTransactionEntityResponseDataInner) GetMerchantReferenceOk() (*string, bool)`

GetMerchantReferenceOk returns a tuple with the MerchantReference field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMerchantReference

`func (o *MerchantTransactionEntityResponseDataInner) SetMerchantReference(v string)`

SetMerchantReference sets MerchantReference field to given value.

### HasMerchantReference

`func (o *MerchantTransactionEntityResponseDataInner) HasMerchantReference() bool`

HasMerchantReference returns a boolean if a field has been set.

### GetAdditionaFields

`func (o *MerchantTransactionEntityResponseDataInner) GetAdditionaFields() string`

GetAdditionaFields returns the AdditionaFields field if non-nil, zero value otherwise.

### GetAdditionaFieldsOk

`func (o *MerchantTransactionEntityResponseDataInner) GetAdditionaFieldsOk() (*string, bool)`

GetAdditionaFieldsOk returns a tuple with the AdditionaFields field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdditionaFields

`func (o *MerchantTransactionEntityResponseDataInner) SetAdditionaFields(v string)`

SetAdditionaFields sets AdditionaFields field to given value.

### HasAdditionaFields

`func (o *MerchantTransactionEntityResponseDataInner) HasAdditionaFields() bool`

HasAdditionaFields returns a boolean if a field has been set.

### GetAdjustmentValue

`func (o *MerchantTransactionEntityResponseDataInner) GetAdjustmentValue() float32`

GetAdjustmentValue returns the AdjustmentValue field if non-nil, zero value otherwise.

### GetAdjustmentValueOk

`func (o *MerchantTransactionEntityResponseDataInner) GetAdjustmentValueOk() (*float32, bool)`

GetAdjustmentValueOk returns a tuple with the AdjustmentValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdjustmentValue

`func (o *MerchantTransactionEntityResponseDataInner) SetAdjustmentValue(v float32)`

SetAdjustmentValue sets AdjustmentValue field to given value.

### HasAdjustmentValue

`func (o *MerchantTransactionEntityResponseDataInner) HasAdjustmentValue() bool`

HasAdjustmentValue returns a boolean if a field has been set.

### GetAdjustmentFixedValue

`func (o *MerchantTransactionEntityResponseDataInner) GetAdjustmentFixedValue() float32`

GetAdjustmentFixedValue returns the AdjustmentFixedValue field if non-nil, zero value otherwise.

### GetAdjustmentFixedValueOk

`func (o *MerchantTransactionEntityResponseDataInner) GetAdjustmentFixedValueOk() (*float32, bool)`

GetAdjustmentFixedValueOk returns a tuple with the AdjustmentFixedValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdjustmentFixedValue

`func (o *MerchantTransactionEntityResponseDataInner) SetAdjustmentFixedValue(v float32)`

SetAdjustmentFixedValue sets AdjustmentFixedValue field to given value.

### HasAdjustmentFixedValue

`func (o *MerchantTransactionEntityResponseDataInner) HasAdjustmentFixedValue() bool`

HasAdjustmentFixedValue returns a boolean if a field has been set.

### GetAdjustmentAmount

`func (o *MerchantTransactionEntityResponseDataInner) GetAdjustmentAmount() float32`

GetAdjustmentAmount returns the AdjustmentAmount field if non-nil, zero value otherwise.

### GetAdjustmentAmountOk

`func (o *MerchantTransactionEntityResponseDataInner) GetAdjustmentAmountOk() (*float32, bool)`

GetAdjustmentAmountOk returns a tuple with the AdjustmentAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdjustmentAmount

`func (o *MerchantTransactionEntityResponseDataInner) SetAdjustmentAmount(v float32)`

SetAdjustmentAmount sets AdjustmentAmount field to given value.

### HasAdjustmentAmount

`func (o *MerchantTransactionEntityResponseDataInner) HasAdjustmentAmount() bool`

HasAdjustmentAmount returns a boolean if a field has been set.

### GetAdjustmentDisplayName

`func (o *MerchantTransactionEntityResponseDataInner) GetAdjustmentDisplayName() string`

GetAdjustmentDisplayName returns the AdjustmentDisplayName field if non-nil, zero value otherwise.

### GetAdjustmentDisplayNameOk

`func (o *MerchantTransactionEntityResponseDataInner) GetAdjustmentDisplayNameOk() (*string, bool)`

GetAdjustmentDisplayNameOk returns a tuple with the AdjustmentDisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdjustmentDisplayName

`func (o *MerchantTransactionEntityResponseDataInner) SetAdjustmentDisplayName(v string)`

SetAdjustmentDisplayName sets AdjustmentDisplayName field to given value.

### HasAdjustmentDisplayName

`func (o *MerchantTransactionEntityResponseDataInner) HasAdjustmentDisplayName() bool`

HasAdjustmentDisplayName returns a boolean if a field has been set.

### GetAdjustmentDescriptorMessage

`func (o *MerchantTransactionEntityResponseDataInner) GetAdjustmentDescriptorMessage() string`

GetAdjustmentDescriptorMessage returns the AdjustmentDescriptorMessage field if non-nil, zero value otherwise.

### GetAdjustmentDescriptorMessageOk

`func (o *MerchantTransactionEntityResponseDataInner) GetAdjustmentDescriptorMessageOk() (*string, bool)`

GetAdjustmentDescriptorMessageOk returns a tuple with the AdjustmentDescriptorMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdjustmentDescriptorMessage

`func (o *MerchantTransactionEntityResponseDataInner) SetAdjustmentDescriptorMessage(v string)`

SetAdjustmentDescriptorMessage sets AdjustmentDescriptorMessage field to given value.

### HasAdjustmentDescriptorMessage

`func (o *MerchantTransactionEntityResponseDataInner) HasAdjustmentDescriptorMessage() bool`

HasAdjustmentDescriptorMessage returns a boolean if a field has been set.

### GetPaymentAdjustmentType

`func (o *MerchantTransactionEntityResponseDataInner) GetPaymentAdjustmentType() string`

GetPaymentAdjustmentType returns the PaymentAdjustmentType field if non-nil, zero value otherwise.

### GetPaymentAdjustmentTypeOk

`func (o *MerchantTransactionEntityResponseDataInner) GetPaymentAdjustmentTypeOk() (*string, bool)`

GetPaymentAdjustmentTypeOk returns a tuple with the PaymentAdjustmentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentAdjustmentType

`func (o *MerchantTransactionEntityResponseDataInner) SetPaymentAdjustmentType(v string)`

SetPaymentAdjustmentType sets PaymentAdjustmentType field to given value.

### HasPaymentAdjustmentType

`func (o *MerchantTransactionEntityResponseDataInner) HasPaymentAdjustmentType() bool`

HasPaymentAdjustmentType returns a boolean if a field has been set.

### GetCommissionType

`func (o *MerchantTransactionEntityResponseDataInner) GetCommissionType() TransactionPaymentResponseAchTenderInfoCommissionType`

GetCommissionType returns the CommissionType field if non-nil, zero value otherwise.

### GetCommissionTypeOk

`func (o *MerchantTransactionEntityResponseDataInner) GetCommissionTypeOk() (*TransactionPaymentResponseAchTenderInfoCommissionType, bool)`

GetCommissionTypeOk returns a tuple with the CommissionType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommissionType

`func (o *MerchantTransactionEntityResponseDataInner) SetCommissionType(v TransactionPaymentResponseAchTenderInfoCommissionType)`

SetCommissionType sets CommissionType field to given value.

### HasCommissionType

`func (o *MerchantTransactionEntityResponseDataInner) HasCommissionType() bool`

HasCommissionType returns a boolean if a field has been set.

### GetCommissionValue

`func (o *MerchantTransactionEntityResponseDataInner) GetCommissionValue() float32`

GetCommissionValue returns the CommissionValue field if non-nil, zero value otherwise.

### GetCommissionValueOk

`func (o *MerchantTransactionEntityResponseDataInner) GetCommissionValueOk() (*float32, bool)`

GetCommissionValueOk returns a tuple with the CommissionValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommissionValue

`func (o *MerchantTransactionEntityResponseDataInner) SetCommissionValue(v float32)`

SetCommissionValue sets CommissionValue field to given value.

### HasCommissionValue

`func (o *MerchantTransactionEntityResponseDataInner) HasCommissionValue() bool`

HasCommissionValue returns a boolean if a field has been set.

### GetCommissionFixedValue

`func (o *MerchantTransactionEntityResponseDataInner) GetCommissionFixedValue() float32`

GetCommissionFixedValue returns the CommissionFixedValue field if non-nil, zero value otherwise.

### GetCommissionFixedValueOk

`func (o *MerchantTransactionEntityResponseDataInner) GetCommissionFixedValueOk() (*float32, bool)`

GetCommissionFixedValueOk returns a tuple with the CommissionFixedValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommissionFixedValue

`func (o *MerchantTransactionEntityResponseDataInner) SetCommissionFixedValue(v float32)`

SetCommissionFixedValue sets CommissionFixedValue field to given value.

### HasCommissionFixedValue

`func (o *MerchantTransactionEntityResponseDataInner) HasCommissionFixedValue() bool`

HasCommissionFixedValue returns a boolean if a field has been set.

### GetAccountToken

`func (o *MerchantTransactionEntityResponseDataInner) GetAccountToken() string`

GetAccountToken returns the AccountToken field if non-nil, zero value otherwise.

### GetAccountTokenOk

`func (o *MerchantTransactionEntityResponseDataInner) GetAccountTokenOk() (*string, bool)`

GetAccountTokenOk returns a tuple with the AccountToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountToken

`func (o *MerchantTransactionEntityResponseDataInner) SetAccountToken(v string)`

SetAccountToken sets AccountToken field to given value.

### HasAccountToken

`func (o *MerchantTransactionEntityResponseDataInner) HasAccountToken() bool`

HasAccountToken returns a boolean if a field has been set.

### GetPaymentType

`func (o *MerchantTransactionEntityResponseDataInner) GetPaymentType() string`

GetPaymentType returns the PaymentType field if non-nil, zero value otherwise.

### GetPaymentTypeOk

`func (o *MerchantTransactionEntityResponseDataInner) GetPaymentTypeOk() (*string, bool)`

GetPaymentTypeOk returns a tuple with the PaymentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentType

`func (o *MerchantTransactionEntityResponseDataInner) SetPaymentType(v string)`

SetPaymentType sets PaymentType field to given value.

### HasPaymentType

`func (o *MerchantTransactionEntityResponseDataInner) HasPaymentType() bool`

HasPaymentType returns a boolean if a field has been set.

### GetPaymentCategory

`func (o *MerchantTransactionEntityResponseDataInner) GetPaymentCategory() string`

GetPaymentCategory returns the PaymentCategory field if non-nil, zero value otherwise.

### GetPaymentCategoryOk

`func (o *MerchantTransactionEntityResponseDataInner) GetPaymentCategoryOk() (*string, bool)`

GetPaymentCategoryOk returns a tuple with the PaymentCategory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentCategory

`func (o *MerchantTransactionEntityResponseDataInner) SetPaymentCategory(v string)`

SetPaymentCategory sets PaymentCategory field to given value.

### HasPaymentCategory

`func (o *MerchantTransactionEntityResponseDataInner) HasPaymentCategory() bool`

HasPaymentCategory returns a boolean if a field has been set.

### GetRefundReason

`func (o *MerchantTransactionEntityResponseDataInner) GetRefundReason() string`

GetRefundReason returns the RefundReason field if non-nil, zero value otherwise.

### GetRefundReasonOk

`func (o *MerchantTransactionEntityResponseDataInner) GetRefundReasonOk() (*string, bool)`

GetRefundReasonOk returns a tuple with the RefundReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefundReason

`func (o *MerchantTransactionEntityResponseDataInner) SetRefundReason(v string)`

SetRefundReason sets RefundReason field to given value.

### HasRefundReason

`func (o *MerchantTransactionEntityResponseDataInner) HasRefundReason() bool`

HasRefundReason returns a boolean if a field has been set.

### GetRefundDetail

`func (o *MerchantTransactionEntityResponseDataInner) GetRefundDetail() string`

GetRefundDetail returns the RefundDetail field if non-nil, zero value otherwise.

### GetRefundDetailOk

`func (o *MerchantTransactionEntityResponseDataInner) GetRefundDetailOk() (*string, bool)`

GetRefundDetailOk returns a tuple with the RefundDetail field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefundDetail

`func (o *MerchantTransactionEntityResponseDataInner) SetRefundDetail(v string)`

SetRefundDetail sets RefundDetail field to given value.

### HasRefundDetail

`func (o *MerchantTransactionEntityResponseDataInner) HasRefundDetail() bool`

HasRefundDetail returns a boolean if a field has been set.

### GetFullAccountNumber

`func (o *MerchantTransactionEntityResponseDataInner) GetFullAccountNumber() string`

GetFullAccountNumber returns the FullAccountNumber field if non-nil, zero value otherwise.

### GetFullAccountNumberOk

`func (o *MerchantTransactionEntityResponseDataInner) GetFullAccountNumberOk() (*string, bool)`

GetFullAccountNumberOk returns a tuple with the FullAccountNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFullAccountNumber

`func (o *MerchantTransactionEntityResponseDataInner) SetFullAccountNumber(v string)`

SetFullAccountNumber sets FullAccountNumber field to given value.

### HasFullAccountNumber

`func (o *MerchantTransactionEntityResponseDataInner) HasFullAccountNumber() bool`

HasFullAccountNumber returns a boolean if a field has been set.

### GetRefundType

`func (o *MerchantTransactionEntityResponseDataInner) GetRefundType() string`

GetRefundType returns the RefundType field if non-nil, zero value otherwise.

### GetRefundTypeOk

`func (o *MerchantTransactionEntityResponseDataInner) GetRefundTypeOk() (*string, bool)`

GetRefundTypeOk returns a tuple with the RefundType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRefundType

`func (o *MerchantTransactionEntityResponseDataInner) SetRefundType(v string)`

SetRefundType sets RefundType field to given value.

### HasRefundType

`func (o *MerchantTransactionEntityResponseDataInner) HasRefundType() bool`

HasRefundType returns a boolean if a field has been set.

### GetSuppressTechnologyFee

`func (o *MerchantTransactionEntityResponseDataInner) GetSuppressTechnologyFee() bool`

GetSuppressTechnologyFee returns the SuppressTechnologyFee field if non-nil, zero value otherwise.

### GetSuppressTechnologyFeeOk

`func (o *MerchantTransactionEntityResponseDataInner) GetSuppressTechnologyFeeOk() (*bool, bool)`

GetSuppressTechnologyFeeOk returns a tuple with the SuppressTechnologyFee field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSuppressTechnologyFee

`func (o *MerchantTransactionEntityResponseDataInner) SetSuppressTechnologyFee(v bool)`

SetSuppressTechnologyFee sets SuppressTechnologyFee field to given value.

### HasSuppressTechnologyFee

`func (o *MerchantTransactionEntityResponseDataInner) HasSuppressTechnologyFee() bool`

HasSuppressTechnologyFee returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



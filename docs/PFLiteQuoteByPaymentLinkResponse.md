# PFLiteQuoteByPaymentLinkResponse

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Id** | Pointer to **string** | Unique identifier of the quote | [optional] 
**QuoteKey** | Pointer to **string** | Key for the quote | [optional] 
**PfType** | Pointer to **string** | Type of premium finance | [optional] 
**IsEndorsement** | Pointer to **bool** | Indicates if it is an endorsement | [optional] 
**MerchantId** | Pointer to **string** | Identifier of the merchant | [optional] 
**ProgramId** | Pointer to **int32** | Identifier of the program | [optional] 
**PaymentLinkId** | Pointer to **string** | Identifier of the payment link | [optional] 
**AccountNumber** | Pointer to **string** | Account number | [optional] 
**QuoteStatus** | Pointer to **string** | The status of the quote. | [optional] 
**Policies** | Pointer to [**[]PFLiteQuoteByPaymentLinkResponsePoliciesInner**](PFLiteQuoteByPaymentLinkResponsePoliciesInner.md) | List of policies associated with the quote | [optional] 
**IsActive** | Pointer to **bool** | Indicates if the quote is active | [optional] [default to true]
**Premium** | Pointer to **float32** | Premium amount | [optional] 
**AdditionalFees** | Pointer to **float32** | Additional fees | [optional] 
**DownAmount** | Pointer to **float32** | Down payment amount | [optional] 
**Tax** | Pointer to **float32** |  | [optional] 
**BrokerFee** | Pointer to **float32** |  | [optional] 
**AmountFinanced** | Pointer to **float32** | Amount financed | [optional] 
**FinanceCharge** | Pointer to **float32** | Finance charge | [optional] 
**TotalPayments** | Pointer to **float32** | Total payments | [optional] 
**PaymentAmount** | Pointer to **float32** | Payment amount | [optional] 
**DocStamp** | Pointer to **int32** | Document stamp | [optional] 
**FirstDueDate** | Pointer to **string** | First due date | [optional] 
**Apr** | Pointer to **float32** | Annual percentage rate | [optional] 
**Installments** | Pointer to **int32** | Number of installments | [optional] 
**BatchId** | Pointer to **string** | Batch identifier | [optional] 
**AutopayStatus** | Pointer to **string** | Autopayment status | [optional] 
**PaymentsRetained** | Pointer to **int32** | Number of payments retained | [optional] 
**PaymentRetainedAmount** | Pointer to **float32** | Amount retained from payments | [optional] 
**RetailAgentRegisterLoginURL** | Pointer to **string** | URL for retail agent registration/login | [optional] 
**InsuredName** | Pointer to **string** | Name of the insured | [optional] 
**IsEsignPFA** | Pointer to **bool** | Indicates if e-signature for PFA is required | [optional] 
**NextPaymentDueDate** | Pointer to **string** | Next payment due date | [optional] 
**LastPaymentDate** | Pointer to **string** | Last payment date | [optional] 
**IsDownPaymentRequired** | Pointer to **bool** | Indicates if down payment is required | [optional] 
**IsEsignRequired** | Pointer to **bool** | Indicates if e-signature is required | [optional] 
**IsDeleted** | Pointer to **bool** | Indicates if the quote is deleted | [optional] 
**CreatedOn** | Pointer to **string** | Creation date and time | [optional] 
**CreatedBy** | Pointer to **string** | Creator of the quote | [optional] 
**ModifiedOn** | Pointer to **string** | Modification date and time | [optional] 
**ModifiedBy** | Pointer to **string** | Modifier of the quote | [optional] 
**UnSignPFA** | Pointer to **string** | Un-signed PFA document | [optional] 
**SignPFA** | Pointer to **string** | Signed PFA document | [optional] 

## Methods

### NewPFLiteQuoteByPaymentLinkResponse

`func NewPFLiteQuoteByPaymentLinkResponse() *PFLiteQuoteByPaymentLinkResponse`

NewPFLiteQuoteByPaymentLinkResponse instantiates a new PFLiteQuoteByPaymentLinkResponse object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPFLiteQuoteByPaymentLinkResponseWithDefaults

`func NewPFLiteQuoteByPaymentLinkResponseWithDefaults() *PFLiteQuoteByPaymentLinkResponse`

NewPFLiteQuoteByPaymentLinkResponseWithDefaults instantiates a new PFLiteQuoteByPaymentLinkResponse object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetId

`func (o *PFLiteQuoteByPaymentLinkResponse) GetId() string`

GetId returns the Id field if non-nil, zero value otherwise.

### GetIdOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetIdOk() (*string, bool)`

GetIdOk returns a tuple with the Id field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetId

`func (o *PFLiteQuoteByPaymentLinkResponse) SetId(v string)`

SetId sets Id field to given value.

### HasId

`func (o *PFLiteQuoteByPaymentLinkResponse) HasId() bool`

HasId returns a boolean if a field has been set.

### GetQuoteKey

`func (o *PFLiteQuoteByPaymentLinkResponse) GetQuoteKey() string`

GetQuoteKey returns the QuoteKey field if non-nil, zero value otherwise.

### GetQuoteKeyOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetQuoteKeyOk() (*string, bool)`

GetQuoteKeyOk returns a tuple with the QuoteKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuoteKey

`func (o *PFLiteQuoteByPaymentLinkResponse) SetQuoteKey(v string)`

SetQuoteKey sets QuoteKey field to given value.

### HasQuoteKey

`func (o *PFLiteQuoteByPaymentLinkResponse) HasQuoteKey() bool`

HasQuoteKey returns a boolean if a field has been set.

### GetPfType

`func (o *PFLiteQuoteByPaymentLinkResponse) GetPfType() string`

GetPfType returns the PfType field if non-nil, zero value otherwise.

### GetPfTypeOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetPfTypeOk() (*string, bool)`

GetPfTypeOk returns a tuple with the PfType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPfType

`func (o *PFLiteQuoteByPaymentLinkResponse) SetPfType(v string)`

SetPfType sets PfType field to given value.

### HasPfType

`func (o *PFLiteQuoteByPaymentLinkResponse) HasPfType() bool`

HasPfType returns a boolean if a field has been set.

### GetIsEndorsement

`func (o *PFLiteQuoteByPaymentLinkResponse) GetIsEndorsement() bool`

GetIsEndorsement returns the IsEndorsement field if non-nil, zero value otherwise.

### GetIsEndorsementOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetIsEndorsementOk() (*bool, bool)`

GetIsEndorsementOk returns a tuple with the IsEndorsement field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEndorsement

`func (o *PFLiteQuoteByPaymentLinkResponse) SetIsEndorsement(v bool)`

SetIsEndorsement sets IsEndorsement field to given value.

### HasIsEndorsement

`func (o *PFLiteQuoteByPaymentLinkResponse) HasIsEndorsement() bool`

HasIsEndorsement returns a boolean if a field has been set.

### GetMerchantId

`func (o *PFLiteQuoteByPaymentLinkResponse) GetMerchantId() string`

GetMerchantId returns the MerchantId field if non-nil, zero value otherwise.

### GetMerchantIdOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetMerchantIdOk() (*string, bool)`

GetMerchantIdOk returns a tuple with the MerchantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMerchantId

`func (o *PFLiteQuoteByPaymentLinkResponse) SetMerchantId(v string)`

SetMerchantId sets MerchantId field to given value.

### HasMerchantId

`func (o *PFLiteQuoteByPaymentLinkResponse) HasMerchantId() bool`

HasMerchantId returns a boolean if a field has been set.

### GetProgramId

`func (o *PFLiteQuoteByPaymentLinkResponse) GetProgramId() int32`

GetProgramId returns the ProgramId field if non-nil, zero value otherwise.

### GetProgramIdOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetProgramIdOk() (*int32, bool)`

GetProgramIdOk returns a tuple with the ProgramId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProgramId

`func (o *PFLiteQuoteByPaymentLinkResponse) SetProgramId(v int32)`

SetProgramId sets ProgramId field to given value.

### HasProgramId

`func (o *PFLiteQuoteByPaymentLinkResponse) HasProgramId() bool`

HasProgramId returns a boolean if a field has been set.

### GetPaymentLinkId

`func (o *PFLiteQuoteByPaymentLinkResponse) GetPaymentLinkId() string`

GetPaymentLinkId returns the PaymentLinkId field if non-nil, zero value otherwise.

### GetPaymentLinkIdOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetPaymentLinkIdOk() (*string, bool)`

GetPaymentLinkIdOk returns a tuple with the PaymentLinkId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentLinkId

`func (o *PFLiteQuoteByPaymentLinkResponse) SetPaymentLinkId(v string)`

SetPaymentLinkId sets PaymentLinkId field to given value.

### HasPaymentLinkId

`func (o *PFLiteQuoteByPaymentLinkResponse) HasPaymentLinkId() bool`

HasPaymentLinkId returns a boolean if a field has been set.

### GetAccountNumber

`func (o *PFLiteQuoteByPaymentLinkResponse) GetAccountNumber() string`

GetAccountNumber returns the AccountNumber field if non-nil, zero value otherwise.

### GetAccountNumberOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetAccountNumberOk() (*string, bool)`

GetAccountNumberOk returns a tuple with the AccountNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountNumber

`func (o *PFLiteQuoteByPaymentLinkResponse) SetAccountNumber(v string)`

SetAccountNumber sets AccountNumber field to given value.

### HasAccountNumber

`func (o *PFLiteQuoteByPaymentLinkResponse) HasAccountNumber() bool`

HasAccountNumber returns a boolean if a field has been set.

### GetQuoteStatus

`func (o *PFLiteQuoteByPaymentLinkResponse) GetQuoteStatus() string`

GetQuoteStatus returns the QuoteStatus field if non-nil, zero value otherwise.

### GetQuoteStatusOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetQuoteStatusOk() (*string, bool)`

GetQuoteStatusOk returns a tuple with the QuoteStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuoteStatus

`func (o *PFLiteQuoteByPaymentLinkResponse) SetQuoteStatus(v string)`

SetQuoteStatus sets QuoteStatus field to given value.

### HasQuoteStatus

`func (o *PFLiteQuoteByPaymentLinkResponse) HasQuoteStatus() bool`

HasQuoteStatus returns a boolean if a field has been set.

### GetPolicies

`func (o *PFLiteQuoteByPaymentLinkResponse) GetPolicies() []PFLiteQuoteByPaymentLinkResponsePoliciesInner`

GetPolicies returns the Policies field if non-nil, zero value otherwise.

### GetPoliciesOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetPoliciesOk() (*[]PFLiteQuoteByPaymentLinkResponsePoliciesInner, bool)`

GetPoliciesOk returns a tuple with the Policies field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPolicies

`func (o *PFLiteQuoteByPaymentLinkResponse) SetPolicies(v []PFLiteQuoteByPaymentLinkResponsePoliciesInner)`

SetPolicies sets Policies field to given value.

### HasPolicies

`func (o *PFLiteQuoteByPaymentLinkResponse) HasPolicies() bool`

HasPolicies returns a boolean if a field has been set.

### GetIsActive

`func (o *PFLiteQuoteByPaymentLinkResponse) GetIsActive() bool`

GetIsActive returns the IsActive field if non-nil, zero value otherwise.

### GetIsActiveOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetIsActiveOk() (*bool, bool)`

GetIsActiveOk returns a tuple with the IsActive field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsActive

`func (o *PFLiteQuoteByPaymentLinkResponse) SetIsActive(v bool)`

SetIsActive sets IsActive field to given value.

### HasIsActive

`func (o *PFLiteQuoteByPaymentLinkResponse) HasIsActive() bool`

HasIsActive returns a boolean if a field has been set.

### GetPremium

`func (o *PFLiteQuoteByPaymentLinkResponse) GetPremium() float32`

GetPremium returns the Premium field if non-nil, zero value otherwise.

### GetPremiumOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetPremiumOk() (*float32, bool)`

GetPremiumOk returns a tuple with the Premium field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPremium

`func (o *PFLiteQuoteByPaymentLinkResponse) SetPremium(v float32)`

SetPremium sets Premium field to given value.

### HasPremium

`func (o *PFLiteQuoteByPaymentLinkResponse) HasPremium() bool`

HasPremium returns a boolean if a field has been set.

### GetAdditionalFees

`func (o *PFLiteQuoteByPaymentLinkResponse) GetAdditionalFees() float32`

GetAdditionalFees returns the AdditionalFees field if non-nil, zero value otherwise.

### GetAdditionalFeesOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetAdditionalFeesOk() (*float32, bool)`

GetAdditionalFeesOk returns a tuple with the AdditionalFees field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdditionalFees

`func (o *PFLiteQuoteByPaymentLinkResponse) SetAdditionalFees(v float32)`

SetAdditionalFees sets AdditionalFees field to given value.

### HasAdditionalFees

`func (o *PFLiteQuoteByPaymentLinkResponse) HasAdditionalFees() bool`

HasAdditionalFees returns a boolean if a field has been set.

### GetDownAmount

`func (o *PFLiteQuoteByPaymentLinkResponse) GetDownAmount() float32`

GetDownAmount returns the DownAmount field if non-nil, zero value otherwise.

### GetDownAmountOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetDownAmountOk() (*float32, bool)`

GetDownAmountOk returns a tuple with the DownAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownAmount

`func (o *PFLiteQuoteByPaymentLinkResponse) SetDownAmount(v float32)`

SetDownAmount sets DownAmount field to given value.

### HasDownAmount

`func (o *PFLiteQuoteByPaymentLinkResponse) HasDownAmount() bool`

HasDownAmount returns a boolean if a field has been set.

### GetTax

`func (o *PFLiteQuoteByPaymentLinkResponse) GetTax() float32`

GetTax returns the Tax field if non-nil, zero value otherwise.

### GetTaxOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetTaxOk() (*float32, bool)`

GetTaxOk returns a tuple with the Tax field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTax

`func (o *PFLiteQuoteByPaymentLinkResponse) SetTax(v float32)`

SetTax sets Tax field to given value.

### HasTax

`func (o *PFLiteQuoteByPaymentLinkResponse) HasTax() bool`

HasTax returns a boolean if a field has been set.

### GetBrokerFee

`func (o *PFLiteQuoteByPaymentLinkResponse) GetBrokerFee() float32`

GetBrokerFee returns the BrokerFee field if non-nil, zero value otherwise.

### GetBrokerFeeOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetBrokerFeeOk() (*float32, bool)`

GetBrokerFeeOk returns a tuple with the BrokerFee field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBrokerFee

`func (o *PFLiteQuoteByPaymentLinkResponse) SetBrokerFee(v float32)`

SetBrokerFee sets BrokerFee field to given value.

### HasBrokerFee

`func (o *PFLiteQuoteByPaymentLinkResponse) HasBrokerFee() bool`

HasBrokerFee returns a boolean if a field has been set.

### GetAmountFinanced

`func (o *PFLiteQuoteByPaymentLinkResponse) GetAmountFinanced() float32`

GetAmountFinanced returns the AmountFinanced field if non-nil, zero value otherwise.

### GetAmountFinancedOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetAmountFinancedOk() (*float32, bool)`

GetAmountFinancedOk returns a tuple with the AmountFinanced field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmountFinanced

`func (o *PFLiteQuoteByPaymentLinkResponse) SetAmountFinanced(v float32)`

SetAmountFinanced sets AmountFinanced field to given value.

### HasAmountFinanced

`func (o *PFLiteQuoteByPaymentLinkResponse) HasAmountFinanced() bool`

HasAmountFinanced returns a boolean if a field has been set.

### GetFinanceCharge

`func (o *PFLiteQuoteByPaymentLinkResponse) GetFinanceCharge() float32`

GetFinanceCharge returns the FinanceCharge field if non-nil, zero value otherwise.

### GetFinanceChargeOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetFinanceChargeOk() (*float32, bool)`

GetFinanceChargeOk returns a tuple with the FinanceCharge field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFinanceCharge

`func (o *PFLiteQuoteByPaymentLinkResponse) SetFinanceCharge(v float32)`

SetFinanceCharge sets FinanceCharge field to given value.

### HasFinanceCharge

`func (o *PFLiteQuoteByPaymentLinkResponse) HasFinanceCharge() bool`

HasFinanceCharge returns a boolean if a field has been set.

### GetTotalPayments

`func (o *PFLiteQuoteByPaymentLinkResponse) GetTotalPayments() float32`

GetTotalPayments returns the TotalPayments field if non-nil, zero value otherwise.

### GetTotalPaymentsOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetTotalPaymentsOk() (*float32, bool)`

GetTotalPaymentsOk returns a tuple with the TotalPayments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetTotalPayments

`func (o *PFLiteQuoteByPaymentLinkResponse) SetTotalPayments(v float32)`

SetTotalPayments sets TotalPayments field to given value.

### HasTotalPayments

`func (o *PFLiteQuoteByPaymentLinkResponse) HasTotalPayments() bool`

HasTotalPayments returns a boolean if a field has been set.

### GetPaymentAmount

`func (o *PFLiteQuoteByPaymentLinkResponse) GetPaymentAmount() float32`

GetPaymentAmount returns the PaymentAmount field if non-nil, zero value otherwise.

### GetPaymentAmountOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetPaymentAmountOk() (*float32, bool)`

GetPaymentAmountOk returns a tuple with the PaymentAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentAmount

`func (o *PFLiteQuoteByPaymentLinkResponse) SetPaymentAmount(v float32)`

SetPaymentAmount sets PaymentAmount field to given value.

### HasPaymentAmount

`func (o *PFLiteQuoteByPaymentLinkResponse) HasPaymentAmount() bool`

HasPaymentAmount returns a boolean if a field has been set.

### GetDocStamp

`func (o *PFLiteQuoteByPaymentLinkResponse) GetDocStamp() int32`

GetDocStamp returns the DocStamp field if non-nil, zero value otherwise.

### GetDocStampOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetDocStampOk() (*int32, bool)`

GetDocStampOk returns a tuple with the DocStamp field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDocStamp

`func (o *PFLiteQuoteByPaymentLinkResponse) SetDocStamp(v int32)`

SetDocStamp sets DocStamp field to given value.

### HasDocStamp

`func (o *PFLiteQuoteByPaymentLinkResponse) HasDocStamp() bool`

HasDocStamp returns a boolean if a field has been set.

### GetFirstDueDate

`func (o *PFLiteQuoteByPaymentLinkResponse) GetFirstDueDate() string`

GetFirstDueDate returns the FirstDueDate field if non-nil, zero value otherwise.

### GetFirstDueDateOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetFirstDueDateOk() (*string, bool)`

GetFirstDueDateOk returns a tuple with the FirstDueDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFirstDueDate

`func (o *PFLiteQuoteByPaymentLinkResponse) SetFirstDueDate(v string)`

SetFirstDueDate sets FirstDueDate field to given value.

### HasFirstDueDate

`func (o *PFLiteQuoteByPaymentLinkResponse) HasFirstDueDate() bool`

HasFirstDueDate returns a boolean if a field has been set.

### GetApr

`func (o *PFLiteQuoteByPaymentLinkResponse) GetApr() float32`

GetApr returns the Apr field if non-nil, zero value otherwise.

### GetAprOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetAprOk() (*float32, bool)`

GetAprOk returns a tuple with the Apr field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetApr

`func (o *PFLiteQuoteByPaymentLinkResponse) SetApr(v float32)`

SetApr sets Apr field to given value.

### HasApr

`func (o *PFLiteQuoteByPaymentLinkResponse) HasApr() bool`

HasApr returns a boolean if a field has been set.

### GetInstallments

`func (o *PFLiteQuoteByPaymentLinkResponse) GetInstallments() int32`

GetInstallments returns the Installments field if non-nil, zero value otherwise.

### GetInstallmentsOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetInstallmentsOk() (*int32, bool)`

GetInstallmentsOk returns a tuple with the Installments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInstallments

`func (o *PFLiteQuoteByPaymentLinkResponse) SetInstallments(v int32)`

SetInstallments sets Installments field to given value.

### HasInstallments

`func (o *PFLiteQuoteByPaymentLinkResponse) HasInstallments() bool`

HasInstallments returns a boolean if a field has been set.

### GetBatchId

`func (o *PFLiteQuoteByPaymentLinkResponse) GetBatchId() string`

GetBatchId returns the BatchId field if non-nil, zero value otherwise.

### GetBatchIdOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetBatchIdOk() (*string, bool)`

GetBatchIdOk returns a tuple with the BatchId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatchId

`func (o *PFLiteQuoteByPaymentLinkResponse) SetBatchId(v string)`

SetBatchId sets BatchId field to given value.

### HasBatchId

`func (o *PFLiteQuoteByPaymentLinkResponse) HasBatchId() bool`

HasBatchId returns a boolean if a field has been set.

### GetAutopayStatus

`func (o *PFLiteQuoteByPaymentLinkResponse) GetAutopayStatus() string`

GetAutopayStatus returns the AutopayStatus field if non-nil, zero value otherwise.

### GetAutopayStatusOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetAutopayStatusOk() (*string, bool)`

GetAutopayStatusOk returns a tuple with the AutopayStatus field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAutopayStatus

`func (o *PFLiteQuoteByPaymentLinkResponse) SetAutopayStatus(v string)`

SetAutopayStatus sets AutopayStatus field to given value.

### HasAutopayStatus

`func (o *PFLiteQuoteByPaymentLinkResponse) HasAutopayStatus() bool`

HasAutopayStatus returns a boolean if a field has been set.

### GetPaymentsRetained

`func (o *PFLiteQuoteByPaymentLinkResponse) GetPaymentsRetained() int32`

GetPaymentsRetained returns the PaymentsRetained field if non-nil, zero value otherwise.

### GetPaymentsRetainedOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetPaymentsRetainedOk() (*int32, bool)`

GetPaymentsRetainedOk returns a tuple with the PaymentsRetained field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentsRetained

`func (o *PFLiteQuoteByPaymentLinkResponse) SetPaymentsRetained(v int32)`

SetPaymentsRetained sets PaymentsRetained field to given value.

### HasPaymentsRetained

`func (o *PFLiteQuoteByPaymentLinkResponse) HasPaymentsRetained() bool`

HasPaymentsRetained returns a boolean if a field has been set.

### GetPaymentRetainedAmount

`func (o *PFLiteQuoteByPaymentLinkResponse) GetPaymentRetainedAmount() float32`

GetPaymentRetainedAmount returns the PaymentRetainedAmount field if non-nil, zero value otherwise.

### GetPaymentRetainedAmountOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetPaymentRetainedAmountOk() (*float32, bool)`

GetPaymentRetainedAmountOk returns a tuple with the PaymentRetainedAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentRetainedAmount

`func (o *PFLiteQuoteByPaymentLinkResponse) SetPaymentRetainedAmount(v float32)`

SetPaymentRetainedAmount sets PaymentRetainedAmount field to given value.

### HasPaymentRetainedAmount

`func (o *PFLiteQuoteByPaymentLinkResponse) HasPaymentRetainedAmount() bool`

HasPaymentRetainedAmount returns a boolean if a field has been set.

### GetRetailAgentRegisterLoginURL

`func (o *PFLiteQuoteByPaymentLinkResponse) GetRetailAgentRegisterLoginURL() string`

GetRetailAgentRegisterLoginURL returns the RetailAgentRegisterLoginURL field if non-nil, zero value otherwise.

### GetRetailAgentRegisterLoginURLOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetRetailAgentRegisterLoginURLOk() (*string, bool)`

GetRetailAgentRegisterLoginURLOk returns a tuple with the RetailAgentRegisterLoginURL field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRetailAgentRegisterLoginURL

`func (o *PFLiteQuoteByPaymentLinkResponse) SetRetailAgentRegisterLoginURL(v string)`

SetRetailAgentRegisterLoginURL sets RetailAgentRegisterLoginURL field to given value.

### HasRetailAgentRegisterLoginURL

`func (o *PFLiteQuoteByPaymentLinkResponse) HasRetailAgentRegisterLoginURL() bool`

HasRetailAgentRegisterLoginURL returns a boolean if a field has been set.

### GetInsuredName

`func (o *PFLiteQuoteByPaymentLinkResponse) GetInsuredName() string`

GetInsuredName returns the InsuredName field if non-nil, zero value otherwise.

### GetInsuredNameOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetInsuredNameOk() (*string, bool)`

GetInsuredNameOk returns a tuple with the InsuredName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInsuredName

`func (o *PFLiteQuoteByPaymentLinkResponse) SetInsuredName(v string)`

SetInsuredName sets InsuredName field to given value.

### HasInsuredName

`func (o *PFLiteQuoteByPaymentLinkResponse) HasInsuredName() bool`

HasInsuredName returns a boolean if a field has been set.

### GetIsEsignPFA

`func (o *PFLiteQuoteByPaymentLinkResponse) GetIsEsignPFA() bool`

GetIsEsignPFA returns the IsEsignPFA field if non-nil, zero value otherwise.

### GetIsEsignPFAOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetIsEsignPFAOk() (*bool, bool)`

GetIsEsignPFAOk returns a tuple with the IsEsignPFA field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEsignPFA

`func (o *PFLiteQuoteByPaymentLinkResponse) SetIsEsignPFA(v bool)`

SetIsEsignPFA sets IsEsignPFA field to given value.

### HasIsEsignPFA

`func (o *PFLiteQuoteByPaymentLinkResponse) HasIsEsignPFA() bool`

HasIsEsignPFA returns a boolean if a field has been set.

### GetNextPaymentDueDate

`func (o *PFLiteQuoteByPaymentLinkResponse) GetNextPaymentDueDate() string`

GetNextPaymentDueDate returns the NextPaymentDueDate field if non-nil, zero value otherwise.

### GetNextPaymentDueDateOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetNextPaymentDueDateOk() (*string, bool)`

GetNextPaymentDueDateOk returns a tuple with the NextPaymentDueDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNextPaymentDueDate

`func (o *PFLiteQuoteByPaymentLinkResponse) SetNextPaymentDueDate(v string)`

SetNextPaymentDueDate sets NextPaymentDueDate field to given value.

### HasNextPaymentDueDate

`func (o *PFLiteQuoteByPaymentLinkResponse) HasNextPaymentDueDate() bool`

HasNextPaymentDueDate returns a boolean if a field has been set.

### GetLastPaymentDate

`func (o *PFLiteQuoteByPaymentLinkResponse) GetLastPaymentDate() string`

GetLastPaymentDate returns the LastPaymentDate field if non-nil, zero value otherwise.

### GetLastPaymentDateOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetLastPaymentDateOk() (*string, bool)`

GetLastPaymentDateOk returns a tuple with the LastPaymentDate field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetLastPaymentDate

`func (o *PFLiteQuoteByPaymentLinkResponse) SetLastPaymentDate(v string)`

SetLastPaymentDate sets LastPaymentDate field to given value.

### HasLastPaymentDate

`func (o *PFLiteQuoteByPaymentLinkResponse) HasLastPaymentDate() bool`

HasLastPaymentDate returns a boolean if a field has been set.

### GetIsDownPaymentRequired

`func (o *PFLiteQuoteByPaymentLinkResponse) GetIsDownPaymentRequired() bool`

GetIsDownPaymentRequired returns the IsDownPaymentRequired field if non-nil, zero value otherwise.

### GetIsDownPaymentRequiredOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetIsDownPaymentRequiredOk() (*bool, bool)`

GetIsDownPaymentRequiredOk returns a tuple with the IsDownPaymentRequired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDownPaymentRequired

`func (o *PFLiteQuoteByPaymentLinkResponse) SetIsDownPaymentRequired(v bool)`

SetIsDownPaymentRequired sets IsDownPaymentRequired field to given value.

### HasIsDownPaymentRequired

`func (o *PFLiteQuoteByPaymentLinkResponse) HasIsDownPaymentRequired() bool`

HasIsDownPaymentRequired returns a boolean if a field has been set.

### GetIsEsignRequired

`func (o *PFLiteQuoteByPaymentLinkResponse) GetIsEsignRequired() bool`

GetIsEsignRequired returns the IsEsignRequired field if non-nil, zero value otherwise.

### GetIsEsignRequiredOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetIsEsignRequiredOk() (*bool, bool)`

GetIsEsignRequiredOk returns a tuple with the IsEsignRequired field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsEsignRequired

`func (o *PFLiteQuoteByPaymentLinkResponse) SetIsEsignRequired(v bool)`

SetIsEsignRequired sets IsEsignRequired field to given value.

### HasIsEsignRequired

`func (o *PFLiteQuoteByPaymentLinkResponse) HasIsEsignRequired() bool`

HasIsEsignRequired returns a boolean if a field has been set.

### GetIsDeleted

`func (o *PFLiteQuoteByPaymentLinkResponse) GetIsDeleted() bool`

GetIsDeleted returns the IsDeleted field if non-nil, zero value otherwise.

### GetIsDeletedOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetIsDeletedOk() (*bool, bool)`

GetIsDeletedOk returns a tuple with the IsDeleted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetIsDeleted

`func (o *PFLiteQuoteByPaymentLinkResponse) SetIsDeleted(v bool)`

SetIsDeleted sets IsDeleted field to given value.

### HasIsDeleted

`func (o *PFLiteQuoteByPaymentLinkResponse) HasIsDeleted() bool`

HasIsDeleted returns a boolean if a field has been set.

### GetCreatedOn

`func (o *PFLiteQuoteByPaymentLinkResponse) GetCreatedOn() string`

GetCreatedOn returns the CreatedOn field if non-nil, zero value otherwise.

### GetCreatedOnOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetCreatedOnOk() (*string, bool)`

GetCreatedOnOk returns a tuple with the CreatedOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedOn

`func (o *PFLiteQuoteByPaymentLinkResponse) SetCreatedOn(v string)`

SetCreatedOn sets CreatedOn field to given value.

### HasCreatedOn

`func (o *PFLiteQuoteByPaymentLinkResponse) HasCreatedOn() bool`

HasCreatedOn returns a boolean if a field has been set.

### GetCreatedBy

`func (o *PFLiteQuoteByPaymentLinkResponse) GetCreatedBy() string`

GetCreatedBy returns the CreatedBy field if non-nil, zero value otherwise.

### GetCreatedByOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetCreatedByOk() (*string, bool)`

GetCreatedByOk returns a tuple with the CreatedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreatedBy

`func (o *PFLiteQuoteByPaymentLinkResponse) SetCreatedBy(v string)`

SetCreatedBy sets CreatedBy field to given value.

### HasCreatedBy

`func (o *PFLiteQuoteByPaymentLinkResponse) HasCreatedBy() bool`

HasCreatedBy returns a boolean if a field has been set.

### GetModifiedOn

`func (o *PFLiteQuoteByPaymentLinkResponse) GetModifiedOn() string`

GetModifiedOn returns the ModifiedOn field if non-nil, zero value otherwise.

### GetModifiedOnOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetModifiedOnOk() (*string, bool)`

GetModifiedOnOk returns a tuple with the ModifiedOn field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedOn

`func (o *PFLiteQuoteByPaymentLinkResponse) SetModifiedOn(v string)`

SetModifiedOn sets ModifiedOn field to given value.

### HasModifiedOn

`func (o *PFLiteQuoteByPaymentLinkResponse) HasModifiedOn() bool`

HasModifiedOn returns a boolean if a field has been set.

### GetModifiedBy

`func (o *PFLiteQuoteByPaymentLinkResponse) GetModifiedBy() string`

GetModifiedBy returns the ModifiedBy field if non-nil, zero value otherwise.

### GetModifiedByOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetModifiedByOk() (*string, bool)`

GetModifiedByOk returns a tuple with the ModifiedBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetModifiedBy

`func (o *PFLiteQuoteByPaymentLinkResponse) SetModifiedBy(v string)`

SetModifiedBy sets ModifiedBy field to given value.

### HasModifiedBy

`func (o *PFLiteQuoteByPaymentLinkResponse) HasModifiedBy() bool`

HasModifiedBy returns a boolean if a field has been set.

### GetUnSignPFA

`func (o *PFLiteQuoteByPaymentLinkResponse) GetUnSignPFA() string`

GetUnSignPFA returns the UnSignPFA field if non-nil, zero value otherwise.

### GetUnSignPFAOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetUnSignPFAOk() (*string, bool)`

GetUnSignPFAOk returns a tuple with the UnSignPFA field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetUnSignPFA

`func (o *PFLiteQuoteByPaymentLinkResponse) SetUnSignPFA(v string)`

SetUnSignPFA sets UnSignPFA field to given value.

### HasUnSignPFA

`func (o *PFLiteQuoteByPaymentLinkResponse) HasUnSignPFA() bool`

HasUnSignPFA returns a boolean if a field has been set.

### GetSignPFA

`func (o *PFLiteQuoteByPaymentLinkResponse) GetSignPFA() string`

GetSignPFA returns the SignPFA field if non-nil, zero value otherwise.

### GetSignPFAOk

`func (o *PFLiteQuoteByPaymentLinkResponse) GetSignPFAOk() (*string, bool)`

GetSignPFAOk returns a tuple with the SignPFA field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetSignPFA

`func (o *PFLiteQuoteByPaymentLinkResponse) SetSignPFA(v string)`

SetSignPFA sets SignPFA field to given value.

### HasSignPFA

`func (o *PFLiteQuoteByPaymentLinkResponse) HasSignPFA() bool`

HasSignPFA returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



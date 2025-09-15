# TransactionDetailResponseTenderInfo

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**BankName** | Pointer to **string** |  | [optional] 
**RoutingNumber** | Pointer to **string** |  | [optional] 
**AccountType** | Pointer to **string** |  | [optional] 
**CheckType** | Pointer to **string** |  | [optional] 
**CheckNumber** | Pointer to **string** |  | [optional] 
**AccountCategory** | Pointer to **string** |  | [optional] 
**AccountHolderName** | Pointer to **string** |  | [optional] 
**NameOnCheck** | Pointer to **string** |  | [optional] 
**CardHolderName** | Pointer to **string** |  | [optional] 
**CardType** | Pointer to **string** |  | [optional] 
**MaskCardNumber** | Pointer to **string** |  | [optional] 
**BinNumber** | Pointer to **string** |  | [optional] 
**CardExpiry** | Pointer to **string** |  | [optional] 
**CaptureAmount** | Pointer to **float32** |  | [optional] 
**Amount** | Pointer to **float32** |  | [optional] 
**ConvenienceAmount** | Pointer to **float32** |  | [optional] 
**AdjustmentPercentValue** | Pointer to **float32** |  | [optional] 
**AdjustmentFixedValue** | Pointer to **float32** |  | [optional] 
**AdjustmentAmount** | Pointer to **float32** |  | [optional] 
**AdjustmentDisplayName** | Pointer to **string** |  | [optional] 
**AdjustmentDescriptorMessage** | Pointer to **string** |  | [optional] 
**PaymentAdjustmentType** | Pointer to **string** |  | [optional] 
**PreAuthCode** | Pointer to **string** |  | [optional] 
**MaskAccount** | Pointer to **string** |  | [optional] 
**AccountToken** | Pointer to **string** |  | [optional] 
**AccountTokenMessage** | Pointer to **string** |  | [optional] 
**CreateAccountToken** | Pointer to **bool** |  | [optional] 
**CommissionType** | Pointer to [**TransactionPaymentResponseAchTenderInfoCommissionType**](TransactionPaymentResponseAchTenderInfoCommissionType.md) |  | [optional] 
**CommissionValue** | Pointer to **float32** |  | [optional] 
**CommissionFixedValue** | Pointer to **float32** |  | [optional] 
**Currency** | Pointer to **string** |  | [optional] 
**FullAccountNumber** | Pointer to **string** |  | [optional] 

## Methods

### NewTransactionDetailResponseTenderInfo

`func NewTransactionDetailResponseTenderInfo() *TransactionDetailResponseTenderInfo`

NewTransactionDetailResponseTenderInfo instantiates a new TransactionDetailResponseTenderInfo object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewTransactionDetailResponseTenderInfoWithDefaults

`func NewTransactionDetailResponseTenderInfoWithDefaults() *TransactionDetailResponseTenderInfo`

NewTransactionDetailResponseTenderInfoWithDefaults instantiates a new TransactionDetailResponseTenderInfo object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetBankName

`func (o *TransactionDetailResponseTenderInfo) GetBankName() string`

GetBankName returns the BankName field if non-nil, zero value otherwise.

### GetBankNameOk

`func (o *TransactionDetailResponseTenderInfo) GetBankNameOk() (*string, bool)`

GetBankNameOk returns a tuple with the BankName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBankName

`func (o *TransactionDetailResponseTenderInfo) SetBankName(v string)`

SetBankName sets BankName field to given value.

### HasBankName

`func (o *TransactionDetailResponseTenderInfo) HasBankName() bool`

HasBankName returns a boolean if a field has been set.

### GetRoutingNumber

`func (o *TransactionDetailResponseTenderInfo) GetRoutingNumber() string`

GetRoutingNumber returns the RoutingNumber field if non-nil, zero value otherwise.

### GetRoutingNumberOk

`func (o *TransactionDetailResponseTenderInfo) GetRoutingNumberOk() (*string, bool)`

GetRoutingNumberOk returns a tuple with the RoutingNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRoutingNumber

`func (o *TransactionDetailResponseTenderInfo) SetRoutingNumber(v string)`

SetRoutingNumber sets RoutingNumber field to given value.

### HasRoutingNumber

`func (o *TransactionDetailResponseTenderInfo) HasRoutingNumber() bool`

HasRoutingNumber returns a boolean if a field has been set.

### GetAccountType

`func (o *TransactionDetailResponseTenderInfo) GetAccountType() string`

GetAccountType returns the AccountType field if non-nil, zero value otherwise.

### GetAccountTypeOk

`func (o *TransactionDetailResponseTenderInfo) GetAccountTypeOk() (*string, bool)`

GetAccountTypeOk returns a tuple with the AccountType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountType

`func (o *TransactionDetailResponseTenderInfo) SetAccountType(v string)`

SetAccountType sets AccountType field to given value.

### HasAccountType

`func (o *TransactionDetailResponseTenderInfo) HasAccountType() bool`

HasAccountType returns a boolean if a field has been set.

### GetCheckType

`func (o *TransactionDetailResponseTenderInfo) GetCheckType() string`

GetCheckType returns the CheckType field if non-nil, zero value otherwise.

### GetCheckTypeOk

`func (o *TransactionDetailResponseTenderInfo) GetCheckTypeOk() (*string, bool)`

GetCheckTypeOk returns a tuple with the CheckType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCheckType

`func (o *TransactionDetailResponseTenderInfo) SetCheckType(v string)`

SetCheckType sets CheckType field to given value.

### HasCheckType

`func (o *TransactionDetailResponseTenderInfo) HasCheckType() bool`

HasCheckType returns a boolean if a field has been set.

### GetCheckNumber

`func (o *TransactionDetailResponseTenderInfo) GetCheckNumber() string`

GetCheckNumber returns the CheckNumber field if non-nil, zero value otherwise.

### GetCheckNumberOk

`func (o *TransactionDetailResponseTenderInfo) GetCheckNumberOk() (*string, bool)`

GetCheckNumberOk returns a tuple with the CheckNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCheckNumber

`func (o *TransactionDetailResponseTenderInfo) SetCheckNumber(v string)`

SetCheckNumber sets CheckNumber field to given value.

### HasCheckNumber

`func (o *TransactionDetailResponseTenderInfo) HasCheckNumber() bool`

HasCheckNumber returns a boolean if a field has been set.

### GetAccountCategory

`func (o *TransactionDetailResponseTenderInfo) GetAccountCategory() string`

GetAccountCategory returns the AccountCategory field if non-nil, zero value otherwise.

### GetAccountCategoryOk

`func (o *TransactionDetailResponseTenderInfo) GetAccountCategoryOk() (*string, bool)`

GetAccountCategoryOk returns a tuple with the AccountCategory field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountCategory

`func (o *TransactionDetailResponseTenderInfo) SetAccountCategory(v string)`

SetAccountCategory sets AccountCategory field to given value.

### HasAccountCategory

`func (o *TransactionDetailResponseTenderInfo) HasAccountCategory() bool`

HasAccountCategory returns a boolean if a field has been set.

### GetAccountHolderName

`func (o *TransactionDetailResponseTenderInfo) GetAccountHolderName() string`

GetAccountHolderName returns the AccountHolderName field if non-nil, zero value otherwise.

### GetAccountHolderNameOk

`func (o *TransactionDetailResponseTenderInfo) GetAccountHolderNameOk() (*string, bool)`

GetAccountHolderNameOk returns a tuple with the AccountHolderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountHolderName

`func (o *TransactionDetailResponseTenderInfo) SetAccountHolderName(v string)`

SetAccountHolderName sets AccountHolderName field to given value.

### HasAccountHolderName

`func (o *TransactionDetailResponseTenderInfo) HasAccountHolderName() bool`

HasAccountHolderName returns a boolean if a field has been set.

### GetNameOnCheck

`func (o *TransactionDetailResponseTenderInfo) GetNameOnCheck() string`

GetNameOnCheck returns the NameOnCheck field if non-nil, zero value otherwise.

### GetNameOnCheckOk

`func (o *TransactionDetailResponseTenderInfo) GetNameOnCheckOk() (*string, bool)`

GetNameOnCheckOk returns a tuple with the NameOnCheck field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetNameOnCheck

`func (o *TransactionDetailResponseTenderInfo) SetNameOnCheck(v string)`

SetNameOnCheck sets NameOnCheck field to given value.

### HasNameOnCheck

`func (o *TransactionDetailResponseTenderInfo) HasNameOnCheck() bool`

HasNameOnCheck returns a boolean if a field has been set.

### GetCardHolderName

`func (o *TransactionDetailResponseTenderInfo) GetCardHolderName() string`

GetCardHolderName returns the CardHolderName field if non-nil, zero value otherwise.

### GetCardHolderNameOk

`func (o *TransactionDetailResponseTenderInfo) GetCardHolderNameOk() (*string, bool)`

GetCardHolderNameOk returns a tuple with the CardHolderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCardHolderName

`func (o *TransactionDetailResponseTenderInfo) SetCardHolderName(v string)`

SetCardHolderName sets CardHolderName field to given value.

### HasCardHolderName

`func (o *TransactionDetailResponseTenderInfo) HasCardHolderName() bool`

HasCardHolderName returns a boolean if a field has been set.

### GetCardType

`func (o *TransactionDetailResponseTenderInfo) GetCardType() string`

GetCardType returns the CardType field if non-nil, zero value otherwise.

### GetCardTypeOk

`func (o *TransactionDetailResponseTenderInfo) GetCardTypeOk() (*string, bool)`

GetCardTypeOk returns a tuple with the CardType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCardType

`func (o *TransactionDetailResponseTenderInfo) SetCardType(v string)`

SetCardType sets CardType field to given value.

### HasCardType

`func (o *TransactionDetailResponseTenderInfo) HasCardType() bool`

HasCardType returns a boolean if a field has been set.

### GetMaskCardNumber

`func (o *TransactionDetailResponseTenderInfo) GetMaskCardNumber() string`

GetMaskCardNumber returns the MaskCardNumber field if non-nil, zero value otherwise.

### GetMaskCardNumberOk

`func (o *TransactionDetailResponseTenderInfo) GetMaskCardNumberOk() (*string, bool)`

GetMaskCardNumberOk returns a tuple with the MaskCardNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaskCardNumber

`func (o *TransactionDetailResponseTenderInfo) SetMaskCardNumber(v string)`

SetMaskCardNumber sets MaskCardNumber field to given value.

### HasMaskCardNumber

`func (o *TransactionDetailResponseTenderInfo) HasMaskCardNumber() bool`

HasMaskCardNumber returns a boolean if a field has been set.

### GetBinNumber

`func (o *TransactionDetailResponseTenderInfo) GetBinNumber() string`

GetBinNumber returns the BinNumber field if non-nil, zero value otherwise.

### GetBinNumberOk

`func (o *TransactionDetailResponseTenderInfo) GetBinNumberOk() (*string, bool)`

GetBinNumberOk returns a tuple with the BinNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBinNumber

`func (o *TransactionDetailResponseTenderInfo) SetBinNumber(v string)`

SetBinNumber sets BinNumber field to given value.

### HasBinNumber

`func (o *TransactionDetailResponseTenderInfo) HasBinNumber() bool`

HasBinNumber returns a boolean if a field has been set.

### GetCardExpiry

`func (o *TransactionDetailResponseTenderInfo) GetCardExpiry() string`

GetCardExpiry returns the CardExpiry field if non-nil, zero value otherwise.

### GetCardExpiryOk

`func (o *TransactionDetailResponseTenderInfo) GetCardExpiryOk() (*string, bool)`

GetCardExpiryOk returns a tuple with the CardExpiry field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCardExpiry

`func (o *TransactionDetailResponseTenderInfo) SetCardExpiry(v string)`

SetCardExpiry sets CardExpiry field to given value.

### HasCardExpiry

`func (o *TransactionDetailResponseTenderInfo) HasCardExpiry() bool`

HasCardExpiry returns a boolean if a field has been set.

### GetCaptureAmount

`func (o *TransactionDetailResponseTenderInfo) GetCaptureAmount() float32`

GetCaptureAmount returns the CaptureAmount field if non-nil, zero value otherwise.

### GetCaptureAmountOk

`func (o *TransactionDetailResponseTenderInfo) GetCaptureAmountOk() (*float32, bool)`

GetCaptureAmountOk returns a tuple with the CaptureAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCaptureAmount

`func (o *TransactionDetailResponseTenderInfo) SetCaptureAmount(v float32)`

SetCaptureAmount sets CaptureAmount field to given value.

### HasCaptureAmount

`func (o *TransactionDetailResponseTenderInfo) HasCaptureAmount() bool`

HasCaptureAmount returns a boolean if a field has been set.

### GetAmount

`func (o *TransactionDetailResponseTenderInfo) GetAmount() float32`

GetAmount returns the Amount field if non-nil, zero value otherwise.

### GetAmountOk

`func (o *TransactionDetailResponseTenderInfo) GetAmountOk() (*float32, bool)`

GetAmountOk returns a tuple with the Amount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAmount

`func (o *TransactionDetailResponseTenderInfo) SetAmount(v float32)`

SetAmount sets Amount field to given value.

### HasAmount

`func (o *TransactionDetailResponseTenderInfo) HasAmount() bool`

HasAmount returns a boolean if a field has been set.

### GetConvenienceAmount

`func (o *TransactionDetailResponseTenderInfo) GetConvenienceAmount() float32`

GetConvenienceAmount returns the ConvenienceAmount field if non-nil, zero value otherwise.

### GetConvenienceAmountOk

`func (o *TransactionDetailResponseTenderInfo) GetConvenienceAmountOk() (*float32, bool)`

GetConvenienceAmountOk returns a tuple with the ConvenienceAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetConvenienceAmount

`func (o *TransactionDetailResponseTenderInfo) SetConvenienceAmount(v float32)`

SetConvenienceAmount sets ConvenienceAmount field to given value.

### HasConvenienceAmount

`func (o *TransactionDetailResponseTenderInfo) HasConvenienceAmount() bool`

HasConvenienceAmount returns a boolean if a field has been set.

### GetAdjustmentPercentValue

`func (o *TransactionDetailResponseTenderInfo) GetAdjustmentPercentValue() float32`

GetAdjustmentPercentValue returns the AdjustmentPercentValue field if non-nil, zero value otherwise.

### GetAdjustmentPercentValueOk

`func (o *TransactionDetailResponseTenderInfo) GetAdjustmentPercentValueOk() (*float32, bool)`

GetAdjustmentPercentValueOk returns a tuple with the AdjustmentPercentValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdjustmentPercentValue

`func (o *TransactionDetailResponseTenderInfo) SetAdjustmentPercentValue(v float32)`

SetAdjustmentPercentValue sets AdjustmentPercentValue field to given value.

### HasAdjustmentPercentValue

`func (o *TransactionDetailResponseTenderInfo) HasAdjustmentPercentValue() bool`

HasAdjustmentPercentValue returns a boolean if a field has been set.

### GetAdjustmentFixedValue

`func (o *TransactionDetailResponseTenderInfo) GetAdjustmentFixedValue() float32`

GetAdjustmentFixedValue returns the AdjustmentFixedValue field if non-nil, zero value otherwise.

### GetAdjustmentFixedValueOk

`func (o *TransactionDetailResponseTenderInfo) GetAdjustmentFixedValueOk() (*float32, bool)`

GetAdjustmentFixedValueOk returns a tuple with the AdjustmentFixedValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdjustmentFixedValue

`func (o *TransactionDetailResponseTenderInfo) SetAdjustmentFixedValue(v float32)`

SetAdjustmentFixedValue sets AdjustmentFixedValue field to given value.

### HasAdjustmentFixedValue

`func (o *TransactionDetailResponseTenderInfo) HasAdjustmentFixedValue() bool`

HasAdjustmentFixedValue returns a boolean if a field has been set.

### GetAdjustmentAmount

`func (o *TransactionDetailResponseTenderInfo) GetAdjustmentAmount() float32`

GetAdjustmentAmount returns the AdjustmentAmount field if non-nil, zero value otherwise.

### GetAdjustmentAmountOk

`func (o *TransactionDetailResponseTenderInfo) GetAdjustmentAmountOk() (*float32, bool)`

GetAdjustmentAmountOk returns a tuple with the AdjustmentAmount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdjustmentAmount

`func (o *TransactionDetailResponseTenderInfo) SetAdjustmentAmount(v float32)`

SetAdjustmentAmount sets AdjustmentAmount field to given value.

### HasAdjustmentAmount

`func (o *TransactionDetailResponseTenderInfo) HasAdjustmentAmount() bool`

HasAdjustmentAmount returns a boolean if a field has been set.

### GetAdjustmentDisplayName

`func (o *TransactionDetailResponseTenderInfo) GetAdjustmentDisplayName() string`

GetAdjustmentDisplayName returns the AdjustmentDisplayName field if non-nil, zero value otherwise.

### GetAdjustmentDisplayNameOk

`func (o *TransactionDetailResponseTenderInfo) GetAdjustmentDisplayNameOk() (*string, bool)`

GetAdjustmentDisplayNameOk returns a tuple with the AdjustmentDisplayName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdjustmentDisplayName

`func (o *TransactionDetailResponseTenderInfo) SetAdjustmentDisplayName(v string)`

SetAdjustmentDisplayName sets AdjustmentDisplayName field to given value.

### HasAdjustmentDisplayName

`func (o *TransactionDetailResponseTenderInfo) HasAdjustmentDisplayName() bool`

HasAdjustmentDisplayName returns a boolean if a field has been set.

### GetAdjustmentDescriptorMessage

`func (o *TransactionDetailResponseTenderInfo) GetAdjustmentDescriptorMessage() string`

GetAdjustmentDescriptorMessage returns the AdjustmentDescriptorMessage field if non-nil, zero value otherwise.

### GetAdjustmentDescriptorMessageOk

`func (o *TransactionDetailResponseTenderInfo) GetAdjustmentDescriptorMessageOk() (*string, bool)`

GetAdjustmentDescriptorMessageOk returns a tuple with the AdjustmentDescriptorMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdjustmentDescriptorMessage

`func (o *TransactionDetailResponseTenderInfo) SetAdjustmentDescriptorMessage(v string)`

SetAdjustmentDescriptorMessage sets AdjustmentDescriptorMessage field to given value.

### HasAdjustmentDescriptorMessage

`func (o *TransactionDetailResponseTenderInfo) HasAdjustmentDescriptorMessage() bool`

HasAdjustmentDescriptorMessage returns a boolean if a field has been set.

### GetPaymentAdjustmentType

`func (o *TransactionDetailResponseTenderInfo) GetPaymentAdjustmentType() string`

GetPaymentAdjustmentType returns the PaymentAdjustmentType field if non-nil, zero value otherwise.

### GetPaymentAdjustmentTypeOk

`func (o *TransactionDetailResponseTenderInfo) GetPaymentAdjustmentTypeOk() (*string, bool)`

GetPaymentAdjustmentTypeOk returns a tuple with the PaymentAdjustmentType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentAdjustmentType

`func (o *TransactionDetailResponseTenderInfo) SetPaymentAdjustmentType(v string)`

SetPaymentAdjustmentType sets PaymentAdjustmentType field to given value.

### HasPaymentAdjustmentType

`func (o *TransactionDetailResponseTenderInfo) HasPaymentAdjustmentType() bool`

HasPaymentAdjustmentType returns a boolean if a field has been set.

### GetPreAuthCode

`func (o *TransactionDetailResponseTenderInfo) GetPreAuthCode() string`

GetPreAuthCode returns the PreAuthCode field if non-nil, zero value otherwise.

### GetPreAuthCodeOk

`func (o *TransactionDetailResponseTenderInfo) GetPreAuthCodeOk() (*string, bool)`

GetPreAuthCodeOk returns a tuple with the PreAuthCode field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPreAuthCode

`func (o *TransactionDetailResponseTenderInfo) SetPreAuthCode(v string)`

SetPreAuthCode sets PreAuthCode field to given value.

### HasPreAuthCode

`func (o *TransactionDetailResponseTenderInfo) HasPreAuthCode() bool`

HasPreAuthCode returns a boolean if a field has been set.

### GetMaskAccount

`func (o *TransactionDetailResponseTenderInfo) GetMaskAccount() string`

GetMaskAccount returns the MaskAccount field if non-nil, zero value otherwise.

### GetMaskAccountOk

`func (o *TransactionDetailResponseTenderInfo) GetMaskAccountOk() (*string, bool)`

GetMaskAccountOk returns a tuple with the MaskAccount field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMaskAccount

`func (o *TransactionDetailResponseTenderInfo) SetMaskAccount(v string)`

SetMaskAccount sets MaskAccount field to given value.

### HasMaskAccount

`func (o *TransactionDetailResponseTenderInfo) HasMaskAccount() bool`

HasMaskAccount returns a boolean if a field has been set.

### GetAccountToken

`func (o *TransactionDetailResponseTenderInfo) GetAccountToken() string`

GetAccountToken returns the AccountToken field if non-nil, zero value otherwise.

### GetAccountTokenOk

`func (o *TransactionDetailResponseTenderInfo) GetAccountTokenOk() (*string, bool)`

GetAccountTokenOk returns a tuple with the AccountToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountToken

`func (o *TransactionDetailResponseTenderInfo) SetAccountToken(v string)`

SetAccountToken sets AccountToken field to given value.

### HasAccountToken

`func (o *TransactionDetailResponseTenderInfo) HasAccountToken() bool`

HasAccountToken returns a boolean if a field has been set.

### GetAccountTokenMessage

`func (o *TransactionDetailResponseTenderInfo) GetAccountTokenMessage() string`

GetAccountTokenMessage returns the AccountTokenMessage field if non-nil, zero value otherwise.

### GetAccountTokenMessageOk

`func (o *TransactionDetailResponseTenderInfo) GetAccountTokenMessageOk() (*string, bool)`

GetAccountTokenMessageOk returns a tuple with the AccountTokenMessage field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountTokenMessage

`func (o *TransactionDetailResponseTenderInfo) SetAccountTokenMessage(v string)`

SetAccountTokenMessage sets AccountTokenMessage field to given value.

### HasAccountTokenMessage

`func (o *TransactionDetailResponseTenderInfo) HasAccountTokenMessage() bool`

HasAccountTokenMessage returns a boolean if a field has been set.

### GetCreateAccountToken

`func (o *TransactionDetailResponseTenderInfo) GetCreateAccountToken() bool`

GetCreateAccountToken returns the CreateAccountToken field if non-nil, zero value otherwise.

### GetCreateAccountTokenOk

`func (o *TransactionDetailResponseTenderInfo) GetCreateAccountTokenOk() (*bool, bool)`

GetCreateAccountTokenOk returns a tuple with the CreateAccountToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreateAccountToken

`func (o *TransactionDetailResponseTenderInfo) SetCreateAccountToken(v bool)`

SetCreateAccountToken sets CreateAccountToken field to given value.

### HasCreateAccountToken

`func (o *TransactionDetailResponseTenderInfo) HasCreateAccountToken() bool`

HasCreateAccountToken returns a boolean if a field has been set.

### GetCommissionType

`func (o *TransactionDetailResponseTenderInfo) GetCommissionType() TransactionPaymentResponseAchTenderInfoCommissionType`

GetCommissionType returns the CommissionType field if non-nil, zero value otherwise.

### GetCommissionTypeOk

`func (o *TransactionDetailResponseTenderInfo) GetCommissionTypeOk() (*TransactionPaymentResponseAchTenderInfoCommissionType, bool)`

GetCommissionTypeOk returns a tuple with the CommissionType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommissionType

`func (o *TransactionDetailResponseTenderInfo) SetCommissionType(v TransactionPaymentResponseAchTenderInfoCommissionType)`

SetCommissionType sets CommissionType field to given value.

### HasCommissionType

`func (o *TransactionDetailResponseTenderInfo) HasCommissionType() bool`

HasCommissionType returns a boolean if a field has been set.

### GetCommissionValue

`func (o *TransactionDetailResponseTenderInfo) GetCommissionValue() float32`

GetCommissionValue returns the CommissionValue field if non-nil, zero value otherwise.

### GetCommissionValueOk

`func (o *TransactionDetailResponseTenderInfo) GetCommissionValueOk() (*float32, bool)`

GetCommissionValueOk returns a tuple with the CommissionValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommissionValue

`func (o *TransactionDetailResponseTenderInfo) SetCommissionValue(v float32)`

SetCommissionValue sets CommissionValue field to given value.

### HasCommissionValue

`func (o *TransactionDetailResponseTenderInfo) HasCommissionValue() bool`

HasCommissionValue returns a boolean if a field has been set.

### GetCommissionFixedValue

`func (o *TransactionDetailResponseTenderInfo) GetCommissionFixedValue() float32`

GetCommissionFixedValue returns the CommissionFixedValue field if non-nil, zero value otherwise.

### GetCommissionFixedValueOk

`func (o *TransactionDetailResponseTenderInfo) GetCommissionFixedValueOk() (*float32, bool)`

GetCommissionFixedValueOk returns a tuple with the CommissionFixedValue field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommissionFixedValue

`func (o *TransactionDetailResponseTenderInfo) SetCommissionFixedValue(v float32)`

SetCommissionFixedValue sets CommissionFixedValue field to given value.

### HasCommissionFixedValue

`func (o *TransactionDetailResponseTenderInfo) HasCommissionFixedValue() bool`

HasCommissionFixedValue returns a boolean if a field has been set.

### GetCurrency

`func (o *TransactionDetailResponseTenderInfo) GetCurrency() string`

GetCurrency returns the Currency field if non-nil, zero value otherwise.

### GetCurrencyOk

`func (o *TransactionDetailResponseTenderInfo) GetCurrencyOk() (*string, bool)`

GetCurrencyOk returns a tuple with the Currency field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCurrency

`func (o *TransactionDetailResponseTenderInfo) SetCurrency(v string)`

SetCurrency sets Currency field to given value.

### HasCurrency

`func (o *TransactionDetailResponseTenderInfo) HasCurrency() bool`

HasCurrency returns a boolean if a field has been set.

### GetFullAccountNumber

`func (o *TransactionDetailResponseTenderInfo) GetFullAccountNumber() string`

GetFullAccountNumber returns the FullAccountNumber field if non-nil, zero value otherwise.

### GetFullAccountNumberOk

`func (o *TransactionDetailResponseTenderInfo) GetFullAccountNumberOk() (*string, bool)`

GetFullAccountNumberOk returns a tuple with the FullAccountNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetFullAccountNumber

`func (o *TransactionDetailResponseTenderInfo) SetFullAccountNumber(v string)`

SetFullAccountNumber sets FullAccountNumber field to given value.

### HasFullAccountNumber

`func (o *TransactionDetailResponseTenderInfo) HasFullAccountNumber() bool`

HasFullAccountNumber returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



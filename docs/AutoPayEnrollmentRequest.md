# AutoPayEnrollmentRequest

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**MerchantId** | Pointer to **string** |  | [optional] 
**QuoteKey** | **string** |  | 
**PaymentIntentId** | **string** |  | 
**EmailAddress** | **string** |  | 
**ProcessMethod** | **string** |  | 
**CreditCardToken** | Pointer to **string** |  | [optional] 
**ChannelType** | Pointer to **string** |  | [optional] 
**CardholderName** | Pointer to **string** |  | [optional] 
**AdyenPSP** | Pointer to **string** |  | [optional] 
**AccountOwnerName** | Pointer to **string** |  | [optional] 
**BankRoutingNumber** | Pointer to **string** |  | [optional] 
**BankAccountNumber** | Pointer to **string** |  | [optional] 
**AccountType** | Pointer to **string** |  | [optional] 

## Methods

### NewAutoPayEnrollmentRequest

`func NewAutoPayEnrollmentRequest(quoteKey string, paymentIntentId string, emailAddress string, processMethod string, ) *AutoPayEnrollmentRequest`

NewAutoPayEnrollmentRequest instantiates a new AutoPayEnrollmentRequest object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewAutoPayEnrollmentRequestWithDefaults

`func NewAutoPayEnrollmentRequestWithDefaults() *AutoPayEnrollmentRequest`

NewAutoPayEnrollmentRequestWithDefaults instantiates a new AutoPayEnrollmentRequest object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetMerchantId

`func (o *AutoPayEnrollmentRequest) GetMerchantId() string`

GetMerchantId returns the MerchantId field if non-nil, zero value otherwise.

### GetMerchantIdOk

`func (o *AutoPayEnrollmentRequest) GetMerchantIdOk() (*string, bool)`

GetMerchantIdOk returns a tuple with the MerchantId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetMerchantId

`func (o *AutoPayEnrollmentRequest) SetMerchantId(v string)`

SetMerchantId sets MerchantId field to given value.

### HasMerchantId

`func (o *AutoPayEnrollmentRequest) HasMerchantId() bool`

HasMerchantId returns a boolean if a field has been set.

### GetQuoteKey

`func (o *AutoPayEnrollmentRequest) GetQuoteKey() string`

GetQuoteKey returns the QuoteKey field if non-nil, zero value otherwise.

### GetQuoteKeyOk

`func (o *AutoPayEnrollmentRequest) GetQuoteKeyOk() (*string, bool)`

GetQuoteKeyOk returns a tuple with the QuoteKey field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuoteKey

`func (o *AutoPayEnrollmentRequest) SetQuoteKey(v string)`

SetQuoteKey sets QuoteKey field to given value.


### GetPaymentIntentId

`func (o *AutoPayEnrollmentRequest) GetPaymentIntentId() string`

GetPaymentIntentId returns the PaymentIntentId field if non-nil, zero value otherwise.

### GetPaymentIntentIdOk

`func (o *AutoPayEnrollmentRequest) GetPaymentIntentIdOk() (*string, bool)`

GetPaymentIntentIdOk returns a tuple with the PaymentIntentId field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetPaymentIntentId

`func (o *AutoPayEnrollmentRequest) SetPaymentIntentId(v string)`

SetPaymentIntentId sets PaymentIntentId field to given value.


### GetEmailAddress

`func (o *AutoPayEnrollmentRequest) GetEmailAddress() string`

GetEmailAddress returns the EmailAddress field if non-nil, zero value otherwise.

### GetEmailAddressOk

`func (o *AutoPayEnrollmentRequest) GetEmailAddressOk() (*string, bool)`

GetEmailAddressOk returns a tuple with the EmailAddress field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEmailAddress

`func (o *AutoPayEnrollmentRequest) SetEmailAddress(v string)`

SetEmailAddress sets EmailAddress field to given value.


### GetProcessMethod

`func (o *AutoPayEnrollmentRequest) GetProcessMethod() string`

GetProcessMethod returns the ProcessMethod field if non-nil, zero value otherwise.

### GetProcessMethodOk

`func (o *AutoPayEnrollmentRequest) GetProcessMethodOk() (*string, bool)`

GetProcessMethodOk returns a tuple with the ProcessMethod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessMethod

`func (o *AutoPayEnrollmentRequest) SetProcessMethod(v string)`

SetProcessMethod sets ProcessMethod field to given value.


### GetCreditCardToken

`func (o *AutoPayEnrollmentRequest) GetCreditCardToken() string`

GetCreditCardToken returns the CreditCardToken field if non-nil, zero value otherwise.

### GetCreditCardTokenOk

`func (o *AutoPayEnrollmentRequest) GetCreditCardTokenOk() (*string, bool)`

GetCreditCardTokenOk returns a tuple with the CreditCardToken field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCreditCardToken

`func (o *AutoPayEnrollmentRequest) SetCreditCardToken(v string)`

SetCreditCardToken sets CreditCardToken field to given value.

### HasCreditCardToken

`func (o *AutoPayEnrollmentRequest) HasCreditCardToken() bool`

HasCreditCardToken returns a boolean if a field has been set.

### GetChannelType

`func (o *AutoPayEnrollmentRequest) GetChannelType() string`

GetChannelType returns the ChannelType field if non-nil, zero value otherwise.

### GetChannelTypeOk

`func (o *AutoPayEnrollmentRequest) GetChannelTypeOk() (*string, bool)`

GetChannelTypeOk returns a tuple with the ChannelType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelType

`func (o *AutoPayEnrollmentRequest) SetChannelType(v string)`

SetChannelType sets ChannelType field to given value.

### HasChannelType

`func (o *AutoPayEnrollmentRequest) HasChannelType() bool`

HasChannelType returns a boolean if a field has been set.

### GetCardholderName

`func (o *AutoPayEnrollmentRequest) GetCardholderName() string`

GetCardholderName returns the CardholderName field if non-nil, zero value otherwise.

### GetCardholderNameOk

`func (o *AutoPayEnrollmentRequest) GetCardholderNameOk() (*string, bool)`

GetCardholderNameOk returns a tuple with the CardholderName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCardholderName

`func (o *AutoPayEnrollmentRequest) SetCardholderName(v string)`

SetCardholderName sets CardholderName field to given value.

### HasCardholderName

`func (o *AutoPayEnrollmentRequest) HasCardholderName() bool`

HasCardholderName returns a boolean if a field has been set.

### GetAdyenPSP

`func (o *AutoPayEnrollmentRequest) GetAdyenPSP() string`

GetAdyenPSP returns the AdyenPSP field if non-nil, zero value otherwise.

### GetAdyenPSPOk

`func (o *AutoPayEnrollmentRequest) GetAdyenPSPOk() (*string, bool)`

GetAdyenPSPOk returns a tuple with the AdyenPSP field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAdyenPSP

`func (o *AutoPayEnrollmentRequest) SetAdyenPSP(v string)`

SetAdyenPSP sets AdyenPSP field to given value.

### HasAdyenPSP

`func (o *AutoPayEnrollmentRequest) HasAdyenPSP() bool`

HasAdyenPSP returns a boolean if a field has been set.

### GetAccountOwnerName

`func (o *AutoPayEnrollmentRequest) GetAccountOwnerName() string`

GetAccountOwnerName returns the AccountOwnerName field if non-nil, zero value otherwise.

### GetAccountOwnerNameOk

`func (o *AutoPayEnrollmentRequest) GetAccountOwnerNameOk() (*string, bool)`

GetAccountOwnerNameOk returns a tuple with the AccountOwnerName field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountOwnerName

`func (o *AutoPayEnrollmentRequest) SetAccountOwnerName(v string)`

SetAccountOwnerName sets AccountOwnerName field to given value.

### HasAccountOwnerName

`func (o *AutoPayEnrollmentRequest) HasAccountOwnerName() bool`

HasAccountOwnerName returns a boolean if a field has been set.

### GetBankRoutingNumber

`func (o *AutoPayEnrollmentRequest) GetBankRoutingNumber() string`

GetBankRoutingNumber returns the BankRoutingNumber field if non-nil, zero value otherwise.

### GetBankRoutingNumberOk

`func (o *AutoPayEnrollmentRequest) GetBankRoutingNumberOk() (*string, bool)`

GetBankRoutingNumberOk returns a tuple with the BankRoutingNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBankRoutingNumber

`func (o *AutoPayEnrollmentRequest) SetBankRoutingNumber(v string)`

SetBankRoutingNumber sets BankRoutingNumber field to given value.

### HasBankRoutingNumber

`func (o *AutoPayEnrollmentRequest) HasBankRoutingNumber() bool`

HasBankRoutingNumber returns a boolean if a field has been set.

### GetBankAccountNumber

`func (o *AutoPayEnrollmentRequest) GetBankAccountNumber() string`

GetBankAccountNumber returns the BankAccountNumber field if non-nil, zero value otherwise.

### GetBankAccountNumberOk

`func (o *AutoPayEnrollmentRequest) GetBankAccountNumberOk() (*string, bool)`

GetBankAccountNumberOk returns a tuple with the BankAccountNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBankAccountNumber

`func (o *AutoPayEnrollmentRequest) SetBankAccountNumber(v string)`

SetBankAccountNumber sets BankAccountNumber field to given value.

### HasBankAccountNumber

`func (o *AutoPayEnrollmentRequest) HasBankAccountNumber() bool`

HasBankAccountNumber returns a boolean if a field has been set.

### GetAccountType

`func (o *AutoPayEnrollmentRequest) GetAccountType() string`

GetAccountType returns the AccountType field if non-nil, zero value otherwise.

### GetAccountTypeOk

`func (o *AutoPayEnrollmentRequest) GetAccountTypeOk() (*string, bool)`

GetAccountTypeOk returns a tuple with the AccountType field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAccountType

`func (o *AutoPayEnrollmentRequest) SetAccountType(v string)`

SetAccountType sets AccountType field to given value.

### HasAccountType

`func (o *AutoPayEnrollmentRequest) HasAccountType() bool`

HasAccountType returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



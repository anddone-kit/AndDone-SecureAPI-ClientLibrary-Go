# PFEndorsementRequestQuoteDetails

## Properties

Name | Type | Description | Notes
------------ | ------------- | ------------- | -------------
**Commercial** | Pointer to **string** | This denotes the Commercial. | [optional] 
**Coupon** | Pointer to **string** | This denotes the Coupon. | [optional] 
**CouponInvoicePrinted** | Pointer to **bool** | This denotes the flag if invoice printed or not. | [optional] 
**Crd** | Pointer to **float32** | This denotes the Crd. | [optional] 
**Interval** | Pointer to **string** | This denotes the Interval. | [optional] 
**Installments** | Pointer to **int32** | This denotes the number of installments. | [optional] 
**ProgramID** | Pointer to **float32** | This denotes the program ID. | [optional] 
**BrokerFee** | Pointer to **float32** | This denotes the broker fees. | [optional] 
**ESignOption** | Pointer to **string** | This denotes the eSign Option. | [optional] 
**ProcessDownPayment** | Pointer to **bool** | This denotes the flag that down payment is processed or not. | [optional] 
**ProcessDownPaymentNoReason** | Pointer to **string** | This denotes the Process Down Payment No Reason. | [optional] 
**DownPaymentMethod** | Pointer to **string** | This denotes the Down Payment Method. | [optional] 
**DownPaymentPaidBy** | Pointer to **string** | This denotes the Down Payment Paid by. | [optional] 
**RecurringACH** | Pointer to [**PFEndorsementRequestQuoteDetailsRecurringACH**](PFEndorsementRequestQuoteDetailsRecurringACH.md) |  | [optional] 
**BatchID** | Pointer to **string** | This denotes the batch ID. | [optional] 
**ReturnPFA** | Pointer to **bool** | This denotes the flag whether to return PFA or not. | [optional] 
**EqualPayments** | Pointer to **string** | This denotes the equal payments. | [optional] 
**QuoteExpirationDays** | Pointer to **float32** | This denotes the number of days to expire. | [optional] 
**BypassCADNB** | Pointer to **bool** | This denotes the flag whether to bypass CADNB. | [optional] 
**AllowZeroAPR** | Pointer to **bool** | This denotes the Allow Zero APR. | [optional] 
**AssociatedAccountNumber** | Pointer to **string** | This denotes the associated account number. | [optional] 
**Channel** | Pointer to **string** | This denotes the channel. | [optional] 
**ChannelVersion** | Pointer to **string** | This denotes the channel version. | [optional] 

## Methods

### NewPFEndorsementRequestQuoteDetails

`func NewPFEndorsementRequestQuoteDetails() *PFEndorsementRequestQuoteDetails`

NewPFEndorsementRequestQuoteDetails instantiates a new PFEndorsementRequestQuoteDetails object
This constructor will assign default values to properties that have it defined,
and makes sure properties required by API are set, but the set of arguments
will change when the set of required properties is changed

### NewPFEndorsementRequestQuoteDetailsWithDefaults

`func NewPFEndorsementRequestQuoteDetailsWithDefaults() *PFEndorsementRequestQuoteDetails`

NewPFEndorsementRequestQuoteDetailsWithDefaults instantiates a new PFEndorsementRequestQuoteDetails object
This constructor will only assign default values to properties that have it defined,
but it doesn't guarantee that properties required by API are set

### GetCommercial

`func (o *PFEndorsementRequestQuoteDetails) GetCommercial() string`

GetCommercial returns the Commercial field if non-nil, zero value otherwise.

### GetCommercialOk

`func (o *PFEndorsementRequestQuoteDetails) GetCommercialOk() (*string, bool)`

GetCommercialOk returns a tuple with the Commercial field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCommercial

`func (o *PFEndorsementRequestQuoteDetails) SetCommercial(v string)`

SetCommercial sets Commercial field to given value.

### HasCommercial

`func (o *PFEndorsementRequestQuoteDetails) HasCommercial() bool`

HasCommercial returns a boolean if a field has been set.

### GetCoupon

`func (o *PFEndorsementRequestQuoteDetails) GetCoupon() string`

GetCoupon returns the Coupon field if non-nil, zero value otherwise.

### GetCouponOk

`func (o *PFEndorsementRequestQuoteDetails) GetCouponOk() (*string, bool)`

GetCouponOk returns a tuple with the Coupon field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCoupon

`func (o *PFEndorsementRequestQuoteDetails) SetCoupon(v string)`

SetCoupon sets Coupon field to given value.

### HasCoupon

`func (o *PFEndorsementRequestQuoteDetails) HasCoupon() bool`

HasCoupon returns a boolean if a field has been set.

### GetCouponInvoicePrinted

`func (o *PFEndorsementRequestQuoteDetails) GetCouponInvoicePrinted() bool`

GetCouponInvoicePrinted returns the CouponInvoicePrinted field if non-nil, zero value otherwise.

### GetCouponInvoicePrintedOk

`func (o *PFEndorsementRequestQuoteDetails) GetCouponInvoicePrintedOk() (*bool, bool)`

GetCouponInvoicePrintedOk returns a tuple with the CouponInvoicePrinted field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCouponInvoicePrinted

`func (o *PFEndorsementRequestQuoteDetails) SetCouponInvoicePrinted(v bool)`

SetCouponInvoicePrinted sets CouponInvoicePrinted field to given value.

### HasCouponInvoicePrinted

`func (o *PFEndorsementRequestQuoteDetails) HasCouponInvoicePrinted() bool`

HasCouponInvoicePrinted returns a boolean if a field has been set.

### GetCrd

`func (o *PFEndorsementRequestQuoteDetails) GetCrd() float32`

GetCrd returns the Crd field if non-nil, zero value otherwise.

### GetCrdOk

`func (o *PFEndorsementRequestQuoteDetails) GetCrdOk() (*float32, bool)`

GetCrdOk returns a tuple with the Crd field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetCrd

`func (o *PFEndorsementRequestQuoteDetails) SetCrd(v float32)`

SetCrd sets Crd field to given value.

### HasCrd

`func (o *PFEndorsementRequestQuoteDetails) HasCrd() bool`

HasCrd returns a boolean if a field has been set.

### GetInterval

`func (o *PFEndorsementRequestQuoteDetails) GetInterval() string`

GetInterval returns the Interval field if non-nil, zero value otherwise.

### GetIntervalOk

`func (o *PFEndorsementRequestQuoteDetails) GetIntervalOk() (*string, bool)`

GetIntervalOk returns a tuple with the Interval field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInterval

`func (o *PFEndorsementRequestQuoteDetails) SetInterval(v string)`

SetInterval sets Interval field to given value.

### HasInterval

`func (o *PFEndorsementRequestQuoteDetails) HasInterval() bool`

HasInterval returns a boolean if a field has been set.

### GetInstallments

`func (o *PFEndorsementRequestQuoteDetails) GetInstallments() int32`

GetInstallments returns the Installments field if non-nil, zero value otherwise.

### GetInstallmentsOk

`func (o *PFEndorsementRequestQuoteDetails) GetInstallmentsOk() (*int32, bool)`

GetInstallmentsOk returns a tuple with the Installments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetInstallments

`func (o *PFEndorsementRequestQuoteDetails) SetInstallments(v int32)`

SetInstallments sets Installments field to given value.

### HasInstallments

`func (o *PFEndorsementRequestQuoteDetails) HasInstallments() bool`

HasInstallments returns a boolean if a field has been set.

### GetProgramID

`func (o *PFEndorsementRequestQuoteDetails) GetProgramID() float32`

GetProgramID returns the ProgramID field if non-nil, zero value otherwise.

### GetProgramIDOk

`func (o *PFEndorsementRequestQuoteDetails) GetProgramIDOk() (*float32, bool)`

GetProgramIDOk returns a tuple with the ProgramID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProgramID

`func (o *PFEndorsementRequestQuoteDetails) SetProgramID(v float32)`

SetProgramID sets ProgramID field to given value.

### HasProgramID

`func (o *PFEndorsementRequestQuoteDetails) HasProgramID() bool`

HasProgramID returns a boolean if a field has been set.

### GetBrokerFee

`func (o *PFEndorsementRequestQuoteDetails) GetBrokerFee() float32`

GetBrokerFee returns the BrokerFee field if non-nil, zero value otherwise.

### GetBrokerFeeOk

`func (o *PFEndorsementRequestQuoteDetails) GetBrokerFeeOk() (*float32, bool)`

GetBrokerFeeOk returns a tuple with the BrokerFee field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBrokerFee

`func (o *PFEndorsementRequestQuoteDetails) SetBrokerFee(v float32)`

SetBrokerFee sets BrokerFee field to given value.

### HasBrokerFee

`func (o *PFEndorsementRequestQuoteDetails) HasBrokerFee() bool`

HasBrokerFee returns a boolean if a field has been set.

### GetESignOption

`func (o *PFEndorsementRequestQuoteDetails) GetESignOption() string`

GetESignOption returns the ESignOption field if non-nil, zero value otherwise.

### GetESignOptionOk

`func (o *PFEndorsementRequestQuoteDetails) GetESignOptionOk() (*string, bool)`

GetESignOptionOk returns a tuple with the ESignOption field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetESignOption

`func (o *PFEndorsementRequestQuoteDetails) SetESignOption(v string)`

SetESignOption sets ESignOption field to given value.

### HasESignOption

`func (o *PFEndorsementRequestQuoteDetails) HasESignOption() bool`

HasESignOption returns a boolean if a field has been set.

### GetProcessDownPayment

`func (o *PFEndorsementRequestQuoteDetails) GetProcessDownPayment() bool`

GetProcessDownPayment returns the ProcessDownPayment field if non-nil, zero value otherwise.

### GetProcessDownPaymentOk

`func (o *PFEndorsementRequestQuoteDetails) GetProcessDownPaymentOk() (*bool, bool)`

GetProcessDownPaymentOk returns a tuple with the ProcessDownPayment field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessDownPayment

`func (o *PFEndorsementRequestQuoteDetails) SetProcessDownPayment(v bool)`

SetProcessDownPayment sets ProcessDownPayment field to given value.

### HasProcessDownPayment

`func (o *PFEndorsementRequestQuoteDetails) HasProcessDownPayment() bool`

HasProcessDownPayment returns a boolean if a field has been set.

### GetProcessDownPaymentNoReason

`func (o *PFEndorsementRequestQuoteDetails) GetProcessDownPaymentNoReason() string`

GetProcessDownPaymentNoReason returns the ProcessDownPaymentNoReason field if non-nil, zero value otherwise.

### GetProcessDownPaymentNoReasonOk

`func (o *PFEndorsementRequestQuoteDetails) GetProcessDownPaymentNoReasonOk() (*string, bool)`

GetProcessDownPaymentNoReasonOk returns a tuple with the ProcessDownPaymentNoReason field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetProcessDownPaymentNoReason

`func (o *PFEndorsementRequestQuoteDetails) SetProcessDownPaymentNoReason(v string)`

SetProcessDownPaymentNoReason sets ProcessDownPaymentNoReason field to given value.

### HasProcessDownPaymentNoReason

`func (o *PFEndorsementRequestQuoteDetails) HasProcessDownPaymentNoReason() bool`

HasProcessDownPaymentNoReason returns a boolean if a field has been set.

### GetDownPaymentMethod

`func (o *PFEndorsementRequestQuoteDetails) GetDownPaymentMethod() string`

GetDownPaymentMethod returns the DownPaymentMethod field if non-nil, zero value otherwise.

### GetDownPaymentMethodOk

`func (o *PFEndorsementRequestQuoteDetails) GetDownPaymentMethodOk() (*string, bool)`

GetDownPaymentMethodOk returns a tuple with the DownPaymentMethod field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownPaymentMethod

`func (o *PFEndorsementRequestQuoteDetails) SetDownPaymentMethod(v string)`

SetDownPaymentMethod sets DownPaymentMethod field to given value.

### HasDownPaymentMethod

`func (o *PFEndorsementRequestQuoteDetails) HasDownPaymentMethod() bool`

HasDownPaymentMethod returns a boolean if a field has been set.

### GetDownPaymentPaidBy

`func (o *PFEndorsementRequestQuoteDetails) GetDownPaymentPaidBy() string`

GetDownPaymentPaidBy returns the DownPaymentPaidBy field if non-nil, zero value otherwise.

### GetDownPaymentPaidByOk

`func (o *PFEndorsementRequestQuoteDetails) GetDownPaymentPaidByOk() (*string, bool)`

GetDownPaymentPaidByOk returns a tuple with the DownPaymentPaidBy field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetDownPaymentPaidBy

`func (o *PFEndorsementRequestQuoteDetails) SetDownPaymentPaidBy(v string)`

SetDownPaymentPaidBy sets DownPaymentPaidBy field to given value.

### HasDownPaymentPaidBy

`func (o *PFEndorsementRequestQuoteDetails) HasDownPaymentPaidBy() bool`

HasDownPaymentPaidBy returns a boolean if a field has been set.

### GetRecurringACH

`func (o *PFEndorsementRequestQuoteDetails) GetRecurringACH() PFEndorsementRequestQuoteDetailsRecurringACH`

GetRecurringACH returns the RecurringACH field if non-nil, zero value otherwise.

### GetRecurringACHOk

`func (o *PFEndorsementRequestQuoteDetails) GetRecurringACHOk() (*PFEndorsementRequestQuoteDetailsRecurringACH, bool)`

GetRecurringACHOk returns a tuple with the RecurringACH field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetRecurringACH

`func (o *PFEndorsementRequestQuoteDetails) SetRecurringACH(v PFEndorsementRequestQuoteDetailsRecurringACH)`

SetRecurringACH sets RecurringACH field to given value.

### HasRecurringACH

`func (o *PFEndorsementRequestQuoteDetails) HasRecurringACH() bool`

HasRecurringACH returns a boolean if a field has been set.

### GetBatchID

`func (o *PFEndorsementRequestQuoteDetails) GetBatchID() string`

GetBatchID returns the BatchID field if non-nil, zero value otherwise.

### GetBatchIDOk

`func (o *PFEndorsementRequestQuoteDetails) GetBatchIDOk() (*string, bool)`

GetBatchIDOk returns a tuple with the BatchID field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBatchID

`func (o *PFEndorsementRequestQuoteDetails) SetBatchID(v string)`

SetBatchID sets BatchID field to given value.

### HasBatchID

`func (o *PFEndorsementRequestQuoteDetails) HasBatchID() bool`

HasBatchID returns a boolean if a field has been set.

### GetReturnPFA

`func (o *PFEndorsementRequestQuoteDetails) GetReturnPFA() bool`

GetReturnPFA returns the ReturnPFA field if non-nil, zero value otherwise.

### GetReturnPFAOk

`func (o *PFEndorsementRequestQuoteDetails) GetReturnPFAOk() (*bool, bool)`

GetReturnPFAOk returns a tuple with the ReturnPFA field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetReturnPFA

`func (o *PFEndorsementRequestQuoteDetails) SetReturnPFA(v bool)`

SetReturnPFA sets ReturnPFA field to given value.

### HasReturnPFA

`func (o *PFEndorsementRequestQuoteDetails) HasReturnPFA() bool`

HasReturnPFA returns a boolean if a field has been set.

### GetEqualPayments

`func (o *PFEndorsementRequestQuoteDetails) GetEqualPayments() string`

GetEqualPayments returns the EqualPayments field if non-nil, zero value otherwise.

### GetEqualPaymentsOk

`func (o *PFEndorsementRequestQuoteDetails) GetEqualPaymentsOk() (*string, bool)`

GetEqualPaymentsOk returns a tuple with the EqualPayments field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetEqualPayments

`func (o *PFEndorsementRequestQuoteDetails) SetEqualPayments(v string)`

SetEqualPayments sets EqualPayments field to given value.

### HasEqualPayments

`func (o *PFEndorsementRequestQuoteDetails) HasEqualPayments() bool`

HasEqualPayments returns a boolean if a field has been set.

### GetQuoteExpirationDays

`func (o *PFEndorsementRequestQuoteDetails) GetQuoteExpirationDays() float32`

GetQuoteExpirationDays returns the QuoteExpirationDays field if non-nil, zero value otherwise.

### GetQuoteExpirationDaysOk

`func (o *PFEndorsementRequestQuoteDetails) GetQuoteExpirationDaysOk() (*float32, bool)`

GetQuoteExpirationDaysOk returns a tuple with the QuoteExpirationDays field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetQuoteExpirationDays

`func (o *PFEndorsementRequestQuoteDetails) SetQuoteExpirationDays(v float32)`

SetQuoteExpirationDays sets QuoteExpirationDays field to given value.

### HasQuoteExpirationDays

`func (o *PFEndorsementRequestQuoteDetails) HasQuoteExpirationDays() bool`

HasQuoteExpirationDays returns a boolean if a field has been set.

### GetBypassCADNB

`func (o *PFEndorsementRequestQuoteDetails) GetBypassCADNB() bool`

GetBypassCADNB returns the BypassCADNB field if non-nil, zero value otherwise.

### GetBypassCADNBOk

`func (o *PFEndorsementRequestQuoteDetails) GetBypassCADNBOk() (*bool, bool)`

GetBypassCADNBOk returns a tuple with the BypassCADNB field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetBypassCADNB

`func (o *PFEndorsementRequestQuoteDetails) SetBypassCADNB(v bool)`

SetBypassCADNB sets BypassCADNB field to given value.

### HasBypassCADNB

`func (o *PFEndorsementRequestQuoteDetails) HasBypassCADNB() bool`

HasBypassCADNB returns a boolean if a field has been set.

### GetAllowZeroAPR

`func (o *PFEndorsementRequestQuoteDetails) GetAllowZeroAPR() bool`

GetAllowZeroAPR returns the AllowZeroAPR field if non-nil, zero value otherwise.

### GetAllowZeroAPROk

`func (o *PFEndorsementRequestQuoteDetails) GetAllowZeroAPROk() (*bool, bool)`

GetAllowZeroAPROk returns a tuple with the AllowZeroAPR field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAllowZeroAPR

`func (o *PFEndorsementRequestQuoteDetails) SetAllowZeroAPR(v bool)`

SetAllowZeroAPR sets AllowZeroAPR field to given value.

### HasAllowZeroAPR

`func (o *PFEndorsementRequestQuoteDetails) HasAllowZeroAPR() bool`

HasAllowZeroAPR returns a boolean if a field has been set.

### GetAssociatedAccountNumber

`func (o *PFEndorsementRequestQuoteDetails) GetAssociatedAccountNumber() string`

GetAssociatedAccountNumber returns the AssociatedAccountNumber field if non-nil, zero value otherwise.

### GetAssociatedAccountNumberOk

`func (o *PFEndorsementRequestQuoteDetails) GetAssociatedAccountNumberOk() (*string, bool)`

GetAssociatedAccountNumberOk returns a tuple with the AssociatedAccountNumber field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetAssociatedAccountNumber

`func (o *PFEndorsementRequestQuoteDetails) SetAssociatedAccountNumber(v string)`

SetAssociatedAccountNumber sets AssociatedAccountNumber field to given value.

### HasAssociatedAccountNumber

`func (o *PFEndorsementRequestQuoteDetails) HasAssociatedAccountNumber() bool`

HasAssociatedAccountNumber returns a boolean if a field has been set.

### GetChannel

`func (o *PFEndorsementRequestQuoteDetails) GetChannel() string`

GetChannel returns the Channel field if non-nil, zero value otherwise.

### GetChannelOk

`func (o *PFEndorsementRequestQuoteDetails) GetChannelOk() (*string, bool)`

GetChannelOk returns a tuple with the Channel field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannel

`func (o *PFEndorsementRequestQuoteDetails) SetChannel(v string)`

SetChannel sets Channel field to given value.

### HasChannel

`func (o *PFEndorsementRequestQuoteDetails) HasChannel() bool`

HasChannel returns a boolean if a field has been set.

### GetChannelVersion

`func (o *PFEndorsementRequestQuoteDetails) GetChannelVersion() string`

GetChannelVersion returns the ChannelVersion field if non-nil, zero value otherwise.

### GetChannelVersionOk

`func (o *PFEndorsementRequestQuoteDetails) GetChannelVersionOk() (*string, bool)`

GetChannelVersionOk returns a tuple with the ChannelVersion field if it's non-nil, zero value otherwise
and a boolean to check if the value has been set.

### SetChannelVersion

`func (o *PFEndorsementRequestQuoteDetails) SetChannelVersion(v string)`

SetChannelVersion sets ChannelVersion field to given value.

### HasChannelVersion

`func (o *PFEndorsementRequestQuoteDetails) HasChannelVersion() bool`

HasChannelVersion returns a boolean if a field has been set.


[[Back to Model list]](../README.md#documentation-for-models) [[Back to API list]](../README.md#documentation-for-api-endpoints) [[Back to README]](../README.md)



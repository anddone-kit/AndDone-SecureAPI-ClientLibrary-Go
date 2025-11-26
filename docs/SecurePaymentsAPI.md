# \SecurePaymentsAPI

All URIs are relative to *https://api.uat.anddone.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**SecurePaymentsExportPost**](SecurePaymentsAPI.md#SecurePaymentsExportPost) | **Post** /secure/payments/export | This API gets Secure payment by search criteria for the merchant.
[**SecurePaymentsPost**](SecurePaymentsAPI.md#SecurePaymentsPost) | **Post** /secure/payments | This API posts new Secure payment request for the merchant.
[**SecurePaymentsSearchPost**](SecurePaymentsAPI.md#SecurePaymentsSearchPost) | **Post** /secure/payments/search | This API gets Secure payment by search criteria for the merchant.
[**SecurePaymentsdetailsPost**](SecurePaymentsAPI.md#SecurePaymentsdetailsPost) | **Post** /secure/paymentsdetails | This API is used for getting details of Payments



## SecurePaymentsExportPost

> SecurePaymentsExportPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).StartDate(startDate).EndDate(endDate).TransactionIds(transactionIds).ReferenceTransactionId(referenceTransactionId).TransactionStatuses(transactionStatuses).CustomerIds(customerIds).TransactionType(transactionType).AuthCode(authCode).CardHolderName(cardHolderName).ShopperName(shopperName).Amount(amount).FromAmount(fromAmount).ToAmount(toAmount).ChannelTypes(channelTypes).MaskAccount(maskAccount).CustomerName(customerName).RecurringId(recurringId).ReferenceNo(referenceNo).ExportToCsv(exportToCsv).ExportToPDF(exportToPDF).TransactionOrigins(transactionOrigins).TransactionSourceType(transactionSourceType).SourceId(sourceId).TraceNumbers(traceNumbers).BinNumber(binNumber).ProcessMethod(processMethod).SearchText(searchText).MerchantReference(merchantReference).AdditionalFields(additionalFields).AdditionalFieldValue(additionalFieldValue).PaymentMethod(paymentMethod).AccountAlias(accountAlias).IsPaid(isPaid).PaymentTypes(paymentTypes).MerchantId(merchantId).PaymentCategories(paymentCategories).SuppressTechnologyFee(suppressTechnologyFee).BatchId(batchId).SortField(sortField).StartRow(startRow).PageSize(pageSize).Asc(asc).Execute()

This API gets Secure payment by search criteria for the merchant.

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	xApiKey := "xApiKey_example" // string | an authorization header
	xAppKey := "xAppKey_example" // string | an authorization header
	xVersion := float32(8.14) // float32 | x-version
	origin := "origin_example" // string | origin
	startDate := "startDate_example" // string | Start date for the transaction search (optional)
	endDate := "endDate_example" // string | End date for the transaction search (optional)
	transactionIds := "transactionIds_example" // string | Transaction identifier (optional)
	referenceTransactionId := "referenceTransactionId_example" // string | Reference transaction identifier (optional)
	transactionStatuses := "transactionStatuses_example" // string | Status of the transaction (optional)
	customerIds := "customerIds_example" // string | Customer IDs associated with the transaction (optional)
	transactionType := "transactionType_example" // string | Type of the transaction (optional)
	authCode := "authCode_example" // string | Authorization code of the transaction (optional)
	cardHolderName := "cardHolderName_example" // string | Name of the cardholder (optional)
	shopperName := "shopperName_example" // string | ShopperName of the cardholder (optional)
	amount := float32(8.14) // float32 | Transaction amount (optional)
	fromAmount := float32(8.14) // float32 | Minimum transaction amount (optional)
	toAmount := float32(8.14) // float32 | Maximum transaction amount (optional)
	channelTypes := "channelTypes_example" // string | Channel types used for the transaction (optional)
	maskAccount := "maskAccount_example" // string | Masked account number (optional)
	customerName := "customerName_example" // string | Name of the customer (optional)
	recurringId := "recurringId_example" // string | Recurring payment ID (optional)
	referenceNo := "referenceNo_example" // string | Reference number (optional)
	exportToCsv := true // bool | Export To Csv (optional)
	exportToPDF := true // bool | Export To PDF (optional)
	transactionOrigins := "transactionOrigins_example" // string | Type of origin used in the transaction (optional)
	transactionSourceType := "transactionSourceType_example" // string | Transaction source type of the transaction (optional)
	sourceId := int32(56) // int32 | Set SourceId (optional)
	traceNumbers := "traceNumbers_example" // string | TraceNumbers associated with the transaction (optional)
	binNumber := "binNumber_example" // string | BinNumber (optional)
	processMethod := "processMethod_example" // string | Process Method used for the transaction (optional)
	searchText := "searchText_example" // string | SearchText of the transaction (optional)
	merchantReference := "merchantReference_example" // string | Merchant Reference of the transaction (optional)
	additionalFields := "additionalFields_example" // string | Additional Fields (optional)
	additionalFieldValue := "additionalFieldValue_example" // string | AdditionalFieldValue (optional)
	paymentMethod := "paymentMethod_example" // string | Payment Method (optional)
	accountAlias := "accountAlias_example" // string | Set AccountAlias (optional)
	isPaid := true // bool | Set IsPaid (optional)
	paymentTypes := "paymentTypes_example" // string | Type of payment used in the transaction (optional)
	merchantId := "merchantId_example" // string | Search with Merchant Id (optional)
	paymentCategories := "paymentCategories_example" // string | Set PaymentCategories (optional)
	suppressTechnologyFee := true // bool | SuppressTechnologyFee (optional)
	batchId := "batchId_example" // string | BatchId (optional)
	sortField := "sortField_example" // string | SortField (optional)
	startRow := int32(56) // int32 | Set StartRow (optional)
	pageSize := int32(56) // int32 | Set PageSize (optional)
	asc := true // bool | Set Asc (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.SecurePaymentsAPI.SecurePaymentsExportPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).StartDate(startDate).EndDate(endDate).TransactionIds(transactionIds).ReferenceTransactionId(referenceTransactionId).TransactionStatuses(transactionStatuses).CustomerIds(customerIds).TransactionType(transactionType).AuthCode(authCode).CardHolderName(cardHolderName).ShopperName(shopperName).Amount(amount).FromAmount(fromAmount).ToAmount(toAmount).ChannelTypes(channelTypes).MaskAccount(maskAccount).CustomerName(customerName).RecurringId(recurringId).ReferenceNo(referenceNo).ExportToCsv(exportToCsv).ExportToPDF(exportToPDF).TransactionOrigins(transactionOrigins).TransactionSourceType(transactionSourceType).SourceId(sourceId).TraceNumbers(traceNumbers).BinNumber(binNumber).ProcessMethod(processMethod).SearchText(searchText).MerchantReference(merchantReference).AdditionalFields(additionalFields).AdditionalFieldValue(additionalFieldValue).PaymentMethod(paymentMethod).AccountAlias(accountAlias).IsPaid(isPaid).PaymentTypes(paymentTypes).MerchantId(merchantId).PaymentCategories(paymentCategories).SuppressTechnologyFee(suppressTechnologyFee).BatchId(batchId).SortField(sortField).StartRow(startRow).PageSize(pageSize).Asc(asc).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurePaymentsAPI.SecurePaymentsExportPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecurePaymentsExportPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **startDate** | **string** | Start date for the transaction search | 
 **endDate** | **string** | End date for the transaction search | 
 **transactionIds** | **string** | Transaction identifier | 
 **referenceTransactionId** | **string** | Reference transaction identifier | 
 **transactionStatuses** | **string** | Status of the transaction | 
 **customerIds** | **string** | Customer IDs associated with the transaction | 
 **transactionType** | **string** | Type of the transaction | 
 **authCode** | **string** | Authorization code of the transaction | 
 **cardHolderName** | **string** | Name of the cardholder | 
 **shopperName** | **string** | ShopperName of the cardholder | 
 **amount** | **float32** | Transaction amount | 
 **fromAmount** | **float32** | Minimum transaction amount | 
 **toAmount** | **float32** | Maximum transaction amount | 
 **channelTypes** | **string** | Channel types used for the transaction | 
 **maskAccount** | **string** | Masked account number | 
 **customerName** | **string** | Name of the customer | 
 **recurringId** | **string** | Recurring payment ID | 
 **referenceNo** | **string** | Reference number | 
 **exportToCsv** | **bool** | Export To Csv | 
 **exportToPDF** | **bool** | Export To PDF | 
 **transactionOrigins** | **string** | Type of origin used in the transaction | 
 **transactionSourceType** | **string** | Transaction source type of the transaction | 
 **sourceId** | **int32** | Set SourceId | 
 **traceNumbers** | **string** | TraceNumbers associated with the transaction | 
 **binNumber** | **string** | BinNumber | 
 **processMethod** | **string** | Process Method used for the transaction | 
 **searchText** | **string** | SearchText of the transaction | 
 **merchantReference** | **string** | Merchant Reference of the transaction | 
 **additionalFields** | **string** | Additional Fields | 
 **additionalFieldValue** | **string** | AdditionalFieldValue | 
 **paymentMethod** | **string** | Payment Method | 
 **accountAlias** | **string** | Set AccountAlias | 
 **isPaid** | **bool** | Set IsPaid | 
 **paymentTypes** | **string** | Type of payment used in the transaction | 
 **merchantId** | **string** | Search with Merchant Id | 
 **paymentCategories** | **string** | Set PaymentCategories | 
 **suppressTechnologyFee** | **bool** | SuppressTechnologyFee | 
 **batchId** | **string** | BatchId | 
 **sortField** | **string** | SortField | 
 **startRow** | **int32** | Set StartRow | 
 **pageSize** | **int32** | Set PageSize | 
 **asc** | **bool** | Set Asc | 

### Return type

 (empty response body)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: text/csv

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SecurePaymentsPost

> TransactionDetailResponse SecurePaymentsPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PaymentRequest(paymentRequest).Execute()

This API posts new Secure payment request for the merchant.

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	xApiKey := "xApiKey_example" // string | an authorization header
	xAppKey := "xAppKey_example" // string | an authorization header
	xVersion := float32(8.14) // float32 | x-version
	origin := "origin_example" // string | origin
	paymentRequest := *openapiclient.NewPaymentRequest("Type_example", "TransactionCode_example", "ChannelType_example", *openapiclient.NewPaymentRequestTenderInfo(float32(123))) // PaymentRequest | Payment Detail

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurePaymentsAPI.SecurePaymentsPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PaymentRequest(paymentRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurePaymentsAPI.SecurePaymentsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecurePaymentsPost`: TransactionDetailResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurePaymentsAPI.SecurePaymentsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecurePaymentsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **paymentRequest** | [**PaymentRequest**](PaymentRequest.md) | Payment Detail | 

### Return type

[**TransactionDetailResponse**](TransactionDetailResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SecurePaymentsSearchPost

> MerchantTransactionEntityResponse SecurePaymentsSearchPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).StartDate(startDate).EndDate(endDate).TransactionIds(transactionIds).ReferenceTransactionId(referenceTransactionId).TransactionStatuses(transactionStatuses).CustomerIds(customerIds).TransactionType(transactionType).AuthCode(authCode).CardHolderName(cardHolderName).ShopperName(shopperName).Amount(amount).FromAmount(fromAmount).ToAmount(toAmount).ChannelTypes(channelTypes).MaskAccount(maskAccount).CustomerName(customerName).RecurringId(recurringId).ReferenceNo(referenceNo).ExportToCsv(exportToCsv).ExportToPDF(exportToPDF).TransactionOrigins(transactionOrigins).TransactionSourceType(transactionSourceType).SourceId(sourceId).TraceNumbers(traceNumbers).BinNumber(binNumber).ProcessMethod(processMethod).SearchText(searchText).MerchantReference(merchantReference).AdditionalFields(additionalFields).AdditionalFieldValue(additionalFieldValue).PaymentMethod(paymentMethod).AccountAlias(accountAlias).IsPaid(isPaid).PaymentTypes(paymentTypes).MerchantId(merchantId).PaymentCategories(paymentCategories).SuppressTechnologyFee(suppressTechnologyFee).BatchId(batchId).TransactionsCount(transactionsCount).SortField(sortField).StartRow(startRow).PageSize(pageSize).Asc(asc).Execute()

This API gets Secure payment by search criteria for the merchant.

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	xApiKey := "xApiKey_example" // string | an authorization header
	xAppKey := "xAppKey_example" // string | an authorization header
	xVersion := float32(8.14) // float32 | x-version
	origin := "origin_example" // string | origin
	startDate := "startDate_example" // string | Start date for the transaction search (optional)
	endDate := "endDate_example" // string | End date for the transaction search (optional)
	transactionIds := "transactionIds_example" // string | Transaction identifier (optional)
	referenceTransactionId := "referenceTransactionId_example" // string | Reference transaction identifier (optional)
	transactionStatuses := "transactionStatuses_example" // string | Status of the transaction (optional)
	customerIds := "customerIds_example" // string | Customer IDs associated with the transaction (optional)
	transactionType := "transactionType_example" // string | Type of the transaction (optional)
	authCode := "authCode_example" // string | Authorization code of the transaction (optional)
	cardHolderName := "cardHolderName_example" // string | Name of the cardholder (optional)
	shopperName := "shopperName_example" // string | ShopperName of the cardholder (optional)
	amount := float32(8.14) // float32 | Transaction amount (optional)
	fromAmount := float32(8.14) // float32 | Minimum transaction amount (optional)
	toAmount := float32(8.14) // float32 | Maximum transaction amount (optional)
	channelTypes := "channelTypes_example" // string | Channel types used for the transaction (optional)
	maskAccount := "maskAccount_example" // string | Masked account number (optional)
	customerName := "customerName_example" // string | Name of the customer (optional)
	recurringId := "recurringId_example" // string | Recurring payment ID (optional)
	referenceNo := "referenceNo_example" // string | Reference number (optional)
	exportToCsv := true // bool | Export To Csv (optional)
	exportToPDF := true // bool | Export To PDF (optional)
	transactionOrigins := "transactionOrigins_example" // string | Type of origin used in the transaction (optional)
	transactionSourceType := "transactionSourceType_example" // string | Transaction source type of the transaction (optional)
	sourceId := int32(56) // int32 | Set SourceId (optional)
	traceNumbers := "traceNumbers_example" // string | TraceNumbers associated with the transaction (optional)
	binNumber := "binNumber_example" // string | BinNumber (optional)
	processMethod := "processMethod_example" // string | Process Method used for the transaction (optional)
	searchText := "searchText_example" // string | SearchText of the transaction (optional)
	merchantReference := "merchantReference_example" // string | Merchant Reference of the transaction (optional)
	additionalFields := "additionalFields_example" // string | Additional Fields (optional)
	additionalFieldValue := "additionalFieldValue_example" // string | AdditionalFieldValue (optional)
	paymentMethod := "paymentMethod_example" // string | Payment Method (optional)
	accountAlias := "accountAlias_example" // string | Set AccountAlias (optional)
	isPaid := true // bool | Set IsPaid (optional)
	paymentTypes := "paymentTypes_example" // string | Type of payment used in the transaction (optional)
	merchantId := "merchantId_example" // string | Search with Merchant Id (optional)
	paymentCategories := "paymentCategories_example" // string | Set PaymentCategories (optional)
	suppressTechnologyFee := true // bool | SuppressTechnologyFee (optional)
	batchId := "batchId_example" // string | BatchId (optional)
	transactionsCount := true // bool | Set whether to return only the transactions count (optional)
	sortField := "sortField_example" // string | SortField (optional)
	startRow := int32(56) // int32 | Set StartRow (optional)
	pageSize := int32(56) // int32 | Set PageSize (optional)
	asc := true // bool | Set Asc (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurePaymentsAPI.SecurePaymentsSearchPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).StartDate(startDate).EndDate(endDate).TransactionIds(transactionIds).ReferenceTransactionId(referenceTransactionId).TransactionStatuses(transactionStatuses).CustomerIds(customerIds).TransactionType(transactionType).AuthCode(authCode).CardHolderName(cardHolderName).ShopperName(shopperName).Amount(amount).FromAmount(fromAmount).ToAmount(toAmount).ChannelTypes(channelTypes).MaskAccount(maskAccount).CustomerName(customerName).RecurringId(recurringId).ReferenceNo(referenceNo).ExportToCsv(exportToCsv).ExportToPDF(exportToPDF).TransactionOrigins(transactionOrigins).TransactionSourceType(transactionSourceType).SourceId(sourceId).TraceNumbers(traceNumbers).BinNumber(binNumber).ProcessMethod(processMethod).SearchText(searchText).MerchantReference(merchantReference).AdditionalFields(additionalFields).AdditionalFieldValue(additionalFieldValue).PaymentMethod(paymentMethod).AccountAlias(accountAlias).IsPaid(isPaid).PaymentTypes(paymentTypes).MerchantId(merchantId).PaymentCategories(paymentCategories).SuppressTechnologyFee(suppressTechnologyFee).BatchId(batchId).TransactionsCount(transactionsCount).SortField(sortField).StartRow(startRow).PageSize(pageSize).Asc(asc).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurePaymentsAPI.SecurePaymentsSearchPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecurePaymentsSearchPost`: MerchantTransactionEntityResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurePaymentsAPI.SecurePaymentsSearchPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecurePaymentsSearchPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **startDate** | **string** | Start date for the transaction search | 
 **endDate** | **string** | End date for the transaction search | 
 **transactionIds** | **string** | Transaction identifier | 
 **referenceTransactionId** | **string** | Reference transaction identifier | 
 **transactionStatuses** | **string** | Status of the transaction | 
 **customerIds** | **string** | Customer IDs associated with the transaction | 
 **transactionType** | **string** | Type of the transaction | 
 **authCode** | **string** | Authorization code of the transaction | 
 **cardHolderName** | **string** | Name of the cardholder | 
 **shopperName** | **string** | ShopperName of the cardholder | 
 **amount** | **float32** | Transaction amount | 
 **fromAmount** | **float32** | Minimum transaction amount | 
 **toAmount** | **float32** | Maximum transaction amount | 
 **channelTypes** | **string** | Channel types used for the transaction | 
 **maskAccount** | **string** | Masked account number | 
 **customerName** | **string** | Name of the customer | 
 **recurringId** | **string** | Recurring payment ID | 
 **referenceNo** | **string** | Reference number | 
 **exportToCsv** | **bool** | Export To Csv | 
 **exportToPDF** | **bool** | Export To PDF | 
 **transactionOrigins** | **string** | Type of origin used in the transaction | 
 **transactionSourceType** | **string** | Transaction source type of the transaction | 
 **sourceId** | **int32** | Set SourceId | 
 **traceNumbers** | **string** | TraceNumbers associated with the transaction | 
 **binNumber** | **string** | BinNumber | 
 **processMethod** | **string** | Process Method used for the transaction | 
 **searchText** | **string** | SearchText of the transaction | 
 **merchantReference** | **string** | Merchant Reference of the transaction | 
 **additionalFields** | **string** | Additional Fields | 
 **additionalFieldValue** | **string** | AdditionalFieldValue | 
 **paymentMethod** | **string** | Payment Method | 
 **accountAlias** | **string** | Set AccountAlias | 
 **isPaid** | **bool** | Set IsPaid | 
 **paymentTypes** | **string** | Type of payment used in the transaction | 
 **merchantId** | **string** | Search with Merchant Id | 
 **paymentCategories** | **string** | Set PaymentCategories | 
 **suppressTechnologyFee** | **bool** | SuppressTechnologyFee | 
 **batchId** | **string** | BatchId | 
 **transactionsCount** | **bool** | Set whether to return only the transactions count | 
 **sortField** | **string** | SortField | 
 **startRow** | **int32** | Set StartRow | 
 **pageSize** | **int32** | Set PageSize | 
 **asc** | **bool** | Set Asc | 

### Return type

[**MerchantTransactionEntityResponse**](MerchantTransactionEntityResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SecurePaymentsdetailsPost

> TransactionPaymentResponse SecurePaymentsdetailsPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecurePaymentDetailsRequest(securePaymentDetailsRequest).Execute()

This API is used for getting details of Payments

### Example

```go
package main

import (
	"context"
	"fmt"
	"os"
	openapiclient "github.com/GIT_USER_ID/GIT_REPO_ID"
)

func main() {
	xApiKey := "xApiKey_example" // string | an authorization header
	xAppKey := "xAppKey_example" // string | an authorization header
	xVersion := float32(8.14) // float32 | x-version
	origin := "origin_example" // string | origin
	securePaymentDetailsRequest := *openapiclient.NewSecurePaymentDetailsRequest("Type_example") // SecurePaymentDetailsRequest | Payment Details Request

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecurePaymentsAPI.SecurePaymentsdetailsPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecurePaymentDetailsRequest(securePaymentDetailsRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecurePaymentsAPI.SecurePaymentsdetailsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecurePaymentsdetailsPost`: TransactionPaymentResponse
	fmt.Fprintf(os.Stdout, "Response from `SecurePaymentsAPI.SecurePaymentsdetailsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecurePaymentsdetailsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **securePaymentDetailsRequest** | [**SecurePaymentDetailsRequest**](SecurePaymentDetailsRequest.md) | Payment Details Request | 

### Return type

[**TransactionPaymentResponse**](TransactionPaymentResponse.md)

### Authorization

No authorization required

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


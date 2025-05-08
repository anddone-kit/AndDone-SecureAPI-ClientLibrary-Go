# \SecureTokenLinksAPI

All URIs are relative to *https://api.uat.anddone.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**SecureTokenlinksDetailsPost**](SecureTokenLinksAPI.md#SecureTokenlinksDetailsPost) | **Post** /secure/tokenlinks/details | This API is used for getting Token Links by TokenLink ID
[**SecureTokenlinksExpirationsPost**](SecureTokenLinksAPI.md#SecureTokenlinksExpirationsPost) | **Post** /secure/tokenlinks/expirations | This API expires the token link.
[**SecureTokenlinksListPost**](SecureTokenLinksAPI.md#SecureTokenlinksListPost) | **Post** /secure/tokenlinks/list | This API is used for getting all Token Links for Merchant
[**SecureTokenlinksPost**](SecureTokenLinksAPI.md#SecureTokenlinksPost) | **Post** /secure/tokenlinks | This API is use to create Secure Token Links
[**SecureTokenlinksPut**](SecureTokenLinksAPI.md#SecureTokenlinksPut) | **Put** /secure/tokenlinks | This API will update the expireIn and paymentType of Token Link.



## SecureTokenlinksDetailsPost

> SecureTokenLinkByIdResponse SecureTokenlinksDetailsPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecureTokenLinkRequest(secureTokenLinkRequest).Execute()

This API is used for getting Token Links by TokenLink ID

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
	secureTokenLinkRequest := *openapiclient.NewSecureTokenLinkRequest("TokenLinkId_example") // SecureTokenLinkRequest | Secure Token Link Id Request

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureTokenLinksAPI.SecureTokenlinksDetailsPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecureTokenLinkRequest(secureTokenLinkRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureTokenLinksAPI.SecureTokenlinksDetailsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecureTokenlinksDetailsPost`: SecureTokenLinkByIdResponse
	fmt.Fprintf(os.Stdout, "Response from `SecureTokenLinksAPI.SecureTokenlinksDetailsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureTokenlinksDetailsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **secureTokenLinkRequest** | [**SecureTokenLinkRequest**](SecureTokenLinkRequest.md) | Secure Token Link Id Request | 

### Return type

[**SecureTokenLinkByIdResponse**](SecureTokenLinkByIdResponse.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SecureTokenlinksExpirationsPost

> SecureTokenLinkExpiredResponse SecureTokenlinksExpirationsPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecureTokenLinkRequest(secureTokenLinkRequest).Execute()

This API expires the token link.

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
	secureTokenLinkRequest := *openapiclient.NewSecureTokenLinkRequest("TokenLinkId_example") // SecureTokenLinkRequest | Secure Token Link Id Request

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureTokenLinksAPI.SecureTokenlinksExpirationsPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecureTokenLinkRequest(secureTokenLinkRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureTokenLinksAPI.SecureTokenlinksExpirationsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecureTokenlinksExpirationsPost`: SecureTokenLinkExpiredResponse
	fmt.Fprintf(os.Stdout, "Response from `SecureTokenLinksAPI.SecureTokenlinksExpirationsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureTokenlinksExpirationsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **secureTokenLinkRequest** | [**SecureTokenLinkRequest**](SecureTokenLinkRequest.md) | Secure Token Link Id Request | 

### Return type

[**SecureTokenLinkExpiredResponse**](SecureTokenLinkExpiredResponse.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SecureTokenlinksListPost

> TokenLinkResponse SecureTokenlinksListPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).Email(email).Status(status).Phone(phone).Statuses(statuses).Title(title).PaymentDescription(paymentDescription).InvoiceNumber(invoiceNumber).ExpiryDate(expiryDate).FromExpiryDate(fromExpiryDate).FreeTextSearch(freeTextSearch).TokenLinkId(tokenLinkId).ToExpiryDate(toExpiryDate).FromDate(fromDate).ToDate(toDate).StartRow(startRow).PageSize(pageSize).SortField(sortField).Asc(asc).Execute()

This API is used for getting all Token Links for Merchant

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
	email := "email_example" // string | email (optional)
	status := "status_example" // string | status (optional)
	phone := "phone_example" // string | phone (optional)
	statuses := "statuses_example" // string | statuses (optional)
	title := "title_example" // string | title (optional)
	paymentDescription := "paymentDescription_example" // string | paymentDescription (optional)
	invoiceNumber := "invoiceNumber_example" // string | invoiceNumber (optional)
	expiryDate := "expiryDate_example" // string | expiryDate (optional)
	fromExpiryDate := "fromExpiryDate_example" // string | fromExpiryDate (optional)
	freeTextSearch := "freeTextSearch_example" // string | freeTextSearch (optional)
	tokenLinkId := "tokenLinkId_example" // string | tokenLinkId (optional)
	toExpiryDate := "toExpiryDate_example" // string | toExpiryDate (optional)
	fromDate := "fromDate_example" // string | fromDate (optional)
	toDate := "toDate_example" // string | toDate (optional)
	startRow := float32(8.14) // float32 | Set StartRow (optional)
	pageSize := float32(8.14) // float32 | Set PageSize (optional)
	sortField := "sortField_example" // string | Set SortField (optional)
	asc := true // bool | Set Asc (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureTokenLinksAPI.SecureTokenlinksListPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).Email(email).Status(status).Phone(phone).Statuses(statuses).Title(title).PaymentDescription(paymentDescription).InvoiceNumber(invoiceNumber).ExpiryDate(expiryDate).FromExpiryDate(fromExpiryDate).FreeTextSearch(freeTextSearch).TokenLinkId(tokenLinkId).ToExpiryDate(toExpiryDate).FromDate(fromDate).ToDate(toDate).StartRow(startRow).PageSize(pageSize).SortField(sortField).Asc(asc).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureTokenLinksAPI.SecureTokenlinksListPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecureTokenlinksListPost`: TokenLinkResponse
	fmt.Fprintf(os.Stdout, "Response from `SecureTokenLinksAPI.SecureTokenlinksListPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureTokenlinksListPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **email** | **string** | email | 
 **status** | **string** | status | 
 **phone** | **string** | phone | 
 **statuses** | **string** | statuses | 
 **title** | **string** | title | 
 **paymentDescription** | **string** | paymentDescription | 
 **invoiceNumber** | **string** | invoiceNumber | 
 **expiryDate** | **string** | expiryDate | 
 **fromExpiryDate** | **string** | fromExpiryDate | 
 **freeTextSearch** | **string** | freeTextSearch | 
 **tokenLinkId** | **string** | tokenLinkId | 
 **toExpiryDate** | **string** | toExpiryDate | 
 **fromDate** | **string** | fromDate | 
 **toDate** | **string** | toDate | 
 **startRow** | **float32** | Set StartRow | 
 **pageSize** | **float32** | Set PageSize | 
 **sortField** | **string** | Set SortField | 
 **asc** | **bool** | Set Asc | 

### Return type

[**TokenLinkResponse**](TokenLinkResponse.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SecureTokenlinksPost

> SecureTokenLinkResponse SecureTokenlinksPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).TokenLinkSecureRequest(tokenLinkSecureRequest).Execute()

This API is use to create Secure Token Links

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
	tokenLinkSecureRequest := *openapiclient.NewTokenLinkSecureRequest("Title_example", int32(123), "ExpireInUnit_example", *openapiclient.NewTokenLinkSecureRequestIntent([]string{"PaymentTypes_example"})) // TokenLinkSecureRequest | Secure Token Link Request

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureTokenLinksAPI.SecureTokenlinksPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).TokenLinkSecureRequest(tokenLinkSecureRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureTokenLinksAPI.SecureTokenlinksPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecureTokenlinksPost`: SecureTokenLinkResponse
	fmt.Fprintf(os.Stdout, "Response from `SecureTokenLinksAPI.SecureTokenlinksPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureTokenlinksPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **tokenLinkSecureRequest** | [**TokenLinkSecureRequest**](TokenLinkSecureRequest.md) | Secure Token Link Request | 

### Return type

[**SecureTokenLinkResponse**](SecureTokenLinkResponse.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## SecureTokenlinksPut

> SecureTokenlinksPut(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecureTokenLinkUpdateRequest(secureTokenLinkUpdateRequest).Execute()

This API will update the expireIn and paymentType of Token Link.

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
	secureTokenLinkUpdateRequest := *openapiclient.NewSecureTokenLinkUpdateRequest("TokenLinkId_example", int32(123), "ExpireInUnit_example", *openapiclient.NewPaymentIntentRequestIntent()) // SecureTokenLinkUpdateRequest | Secure Token Link Update Request

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.SecureTokenLinksAPI.SecureTokenlinksPut(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecureTokenLinkUpdateRequest(secureTokenLinkUpdateRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureTokenLinksAPI.SecureTokenlinksPut``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureTokenlinksPutRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **secureTokenLinkUpdateRequest** | [**SecureTokenLinkUpdateRequest**](SecureTokenLinkUpdateRequest.md) | Secure Token Link Update Request | 

### Return type

 (empty response body)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: Not defined

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


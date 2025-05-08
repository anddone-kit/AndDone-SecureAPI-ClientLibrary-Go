# \SecureTokenManagementAPI

All URIs are relative to *https://api.uat.anddone.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**SecureTokensActivationsDelete**](SecureTokenManagementAPI.md#SecureTokensActivationsDelete) | **Delete** /secure/tokens/activations | This API is used for deactivating merchant token securely
[**SecureTokensDetailsPost**](SecureTokenManagementAPI.md#SecureTokensDetailsPost) | **Post** /secure/tokens/details | This API is used for getting details of Merchant Token by Token link.



## SecureTokensActivationsDelete

> SecureTokensActivationsDelete(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).TokenRequest(tokenRequest).Execute()

This API is used for deactivating merchant token securely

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
	tokenRequest := *openapiclient.NewTokenRequest("Token_example") // TokenRequest | secure merchant token request

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.SecureTokenManagementAPI.SecureTokensActivationsDelete(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).TokenRequest(tokenRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureTokenManagementAPI.SecureTokensActivationsDelete``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureTokensActivationsDeleteRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **tokenRequest** | [**TokenRequest**](TokenRequest.md) | secure merchant token request | 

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


## SecureTokensDetailsPost

> SecureMerchantTokenShortResponse SecureTokensDetailsPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecureTokenLinkRequest(secureTokenLinkRequest).Execute()

This API is used for getting details of Merchant Token by Token link.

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
	resp, r, err := apiClient.SecureTokenManagementAPI.SecureTokensDetailsPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecureTokenLinkRequest(secureTokenLinkRequest).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureTokenManagementAPI.SecureTokensDetailsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `SecureTokensDetailsPost`: SecureMerchantTokenShortResponse
	fmt.Fprintf(os.Stdout, "Response from `SecureTokenManagementAPI.SecureTokensDetailsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiSecureTokensDetailsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **secureTokenLinkRequest** | [**SecureTokenLinkRequest**](SecureTokenLinkRequest.md) | Secure Token Link Id Request | 

### Return type

[**SecureMerchantTokenShortResponse**](SecureMerchantTokenShortResponse.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


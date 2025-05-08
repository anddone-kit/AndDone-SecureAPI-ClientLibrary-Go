# \SecureVendorManagementAPI

All URIs are relative to *https://api.uat.anddone.com*

Method | HTTP request | Description
------------- | ------------- | -------------
[**VendorapiSecureMerchantsVendorsDeletePost**](SecureVendorManagementAPI.md#VendorapiSecureMerchantsVendorsDeletePost) | **Post** /vendorapi/secure/merchants/vendors/delete | This API deletes vendor into system
[**VendorapiSecureMerchantsVendorsDetailsPost**](SecureVendorManagementAPI.md#VendorapiSecureMerchantsVendorsDetailsPost) | **Post** /vendorapi/secure/merchants/vendors/details | This API gets details of particular vendor
[**VendorapiSecureMerchantsVendorsEditPost**](SecureVendorManagementAPI.md#VendorapiSecureMerchantsVendorsEditPost) | **Post** /vendorapi/secure/merchants/vendors/edit | This API Updates the existing vendor
[**VendorapiSecureMerchantsVendorsPost**](SecureVendorManagementAPI.md#VendorapiSecureMerchantsVendorsPost) | **Post** /vendorapi/secure/merchants/vendors | This API creates vendor into system
[**VendorapiSecureMerchantsVendorsSearchPost**](SecureVendorManagementAPI.md#VendorapiSecureMerchantsVendorsSearchPost) | **Post** /vendorapi/secure/merchants/vendors/search | This API returns list of all the Vendors of Merchant
[**VendorapiSecureMerchantsVendorsSuspendPost**](SecureVendorManagementAPI.md#VendorapiSecureMerchantsVendorsSuspendPost) | **Post** /vendorapi/secure/merchants/vendors/suspend | This API suspends vendor into system
[**VendorapiSecureMerchantsVendorsTimelinePost**](SecureVendorManagementAPI.md#VendorapiSecureMerchantsVendorsTimelinePost) | **Post** /vendorapi/secure/merchants/vendors/timeline | This API gets timeline of particular vendor
[**VendorapiSecureMerchantsVendorsUnsuspendPost**](SecureVendorManagementAPI.md#VendorapiSecureMerchantsVendorsUnsuspendPost) | **Post** /vendorapi/secure/merchants/vendors/unsuspend | This API unsuspends vendor into system



## VendorapiSecureMerchantsVendorsDeletePost

> VendorapiSecureMerchantsVendorsDeletePost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecureVendorStatusRequestDTO(secureVendorStatusRequestDTO).Execute()

This API deletes vendor into system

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
	secureVendorStatusRequestDTO := *openapiclient.NewSecureVendorStatusRequestDTO("VendorId_example", "Reason_example") // SecureVendorStatusRequestDTO | SecureVendorStatusRequestDTO

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.SecureVendorManagementAPI.VendorapiSecureMerchantsVendorsDeletePost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecureVendorStatusRequestDTO(secureVendorStatusRequestDTO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureVendorManagementAPI.VendorapiSecureMerchantsVendorsDeletePost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiVendorapiSecureMerchantsVendorsDeletePostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **secureVendorStatusRequestDTO** | [**SecureVendorStatusRequestDTO**](SecureVendorStatusRequestDTO.md) | SecureVendorStatusRequestDTO | 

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


## VendorapiSecureMerchantsVendorsDetailsPost

> VendorResponseDTO VendorapiSecureMerchantsVendorsDetailsPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecureVendorRequestDTO(secureVendorRequestDTO).Execute()

This API gets details of particular vendor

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
	secureVendorRequestDTO := *openapiclient.NewSecureVendorRequestDTO("VendorId_example") // SecureVendorRequestDTO | SecureVendorRequestDTO

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureVendorManagementAPI.VendorapiSecureMerchantsVendorsDetailsPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecureVendorRequestDTO(secureVendorRequestDTO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureVendorManagementAPI.VendorapiSecureMerchantsVendorsDetailsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VendorapiSecureMerchantsVendorsDetailsPost`: VendorResponseDTO
	fmt.Fprintf(os.Stdout, "Response from `SecureVendorManagementAPI.VendorapiSecureMerchantsVendorsDetailsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiVendorapiSecureMerchantsVendorsDetailsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **secureVendorRequestDTO** | [**SecureVendorRequestDTO**](SecureVendorRequestDTO.md) | SecureVendorRequestDTO | 

### Return type

[**VendorResponseDTO**](VendorResponseDTO.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VendorapiSecureMerchantsVendorsEditPost

> SecureVendorResponseDTO VendorapiSecureMerchantsVendorsEditPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecureVendorUpdateRequestDTO(secureVendorUpdateRequestDTO).Execute()

This API Updates the existing vendor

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
	secureVendorUpdateRequestDTO := *openapiclient.NewSecureVendorUpdateRequestDTO("VendorId_example") // SecureVendorUpdateRequestDTO | SecureVendorUpdateRequestDTO

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureVendorManagementAPI.VendorapiSecureMerchantsVendorsEditPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecureVendorUpdateRequestDTO(secureVendorUpdateRequestDTO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureVendorManagementAPI.VendorapiSecureMerchantsVendorsEditPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VendorapiSecureMerchantsVendorsEditPost`: SecureVendorResponseDTO
	fmt.Fprintf(os.Stdout, "Response from `SecureVendorManagementAPI.VendorapiSecureMerchantsVendorsEditPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiVendorapiSecureMerchantsVendorsEditPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **secureVendorUpdateRequestDTO** | [**SecureVendorUpdateRequestDTO**](SecureVendorUpdateRequestDTO.md) | SecureVendorUpdateRequestDTO | 

### Return type

[**SecureVendorResponseDTO**](SecureVendorResponseDTO.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VendorapiSecureMerchantsVendorsPost

> SecureVendorResponseDTO VendorapiSecureMerchantsVendorsPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).VendorRequestDTO(vendorRequestDTO).Execute()

This API creates vendor into system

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
	vendorRequestDTO := *openapiclient.NewVendorRequestDTO("VendorName_example", "VendorDbName_example", "LegalEntityType_example", "PaymentMethodType_example", "NotificationType_example", "PhoneNumber_example", "Email_example", *openapiclient.NewVendorRequestDTOPhysicalAddress("Attention_example", "AddressLine1_example", "City_example", "State_example", "Country_example", "PostalCode_example", "AddressSource_example")) // VendorRequestDTO | VendorRequestDTO

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureVendorManagementAPI.VendorapiSecureMerchantsVendorsPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).VendorRequestDTO(vendorRequestDTO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureVendorManagementAPI.VendorapiSecureMerchantsVendorsPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VendorapiSecureMerchantsVendorsPost`: SecureVendorResponseDTO
	fmt.Fprintf(os.Stdout, "Response from `SecureVendorManagementAPI.VendorapiSecureMerchantsVendorsPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiVendorapiSecureMerchantsVendorsPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **vendorRequestDTO** | [**VendorRequestDTO**](VendorRequestDTO.md) | VendorRequestDTO | 

### Return type

[**SecureVendorResponseDTO**](SecureVendorResponseDTO.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VendorapiSecureMerchantsVendorsSearchPost

> PageVendorResponseDTO VendorapiSecureMerchantsVendorsSearchPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PaymentMethodType(paymentMethodType).Attention(attention).VendorId(vendorId).VendorName(vendorName).VendorStatus(vendorStatus).CreatedBy(createdBy).StartDate(startDate).EndDate(endDate).PageSize(pageSize).SearchText(searchText).SortField(sortField).StartRow(startRow).Asc(asc).Execute()

This API returns list of all the Vendors of Merchant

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
	paymentMethodType := "paymentMethodType_example" // string | Set paymentMethodType (optional)
	attention := "attention_example" // string | Set attention (optional)
	vendorId := "vendorId_example" // string | Set vendorId (optional)
	vendorName := "vendorName_example" // string | Set vendorName (optional)
	vendorStatus := "vendorStatus_example" // string | Set vendorStatus (optional)
	createdBy := "createdBy_example" // string | Set createdBy (optional)
	startDate := "startDate_example" // string | set start Date (optional)
	endDate := "endDate_example" // string | set end Date (optional)
	pageSize := float32(8.14) // float32 | Set PageSize (optional)
	searchText := "searchText_example" // string | search Text (optional)
	sortField := "sortField_example" // string | Set SortField (optional)
	startRow := "startRow_example" // string | Set StartRow (optional)
	asc := true // bool | Set Asc (optional)

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureVendorManagementAPI.VendorapiSecureMerchantsVendorsSearchPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).PaymentMethodType(paymentMethodType).Attention(attention).VendorId(vendorId).VendorName(vendorName).VendorStatus(vendorStatus).CreatedBy(createdBy).StartDate(startDate).EndDate(endDate).PageSize(pageSize).SearchText(searchText).SortField(sortField).StartRow(startRow).Asc(asc).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureVendorManagementAPI.VendorapiSecureMerchantsVendorsSearchPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VendorapiSecureMerchantsVendorsSearchPost`: PageVendorResponseDTO
	fmt.Fprintf(os.Stdout, "Response from `SecureVendorManagementAPI.VendorapiSecureMerchantsVendorsSearchPost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiVendorapiSecureMerchantsVendorsSearchPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **paymentMethodType** | **string** | Set paymentMethodType | 
 **attention** | **string** | Set attention | 
 **vendorId** | **string** | Set vendorId | 
 **vendorName** | **string** | Set vendorName | 
 **vendorStatus** | **string** | Set vendorStatus | 
 **createdBy** | **string** | Set createdBy | 
 **startDate** | **string** | set start Date | 
 **endDate** | **string** | set end Date | 
 **pageSize** | **float32** | Set PageSize | 
 **searchText** | **string** | search Text | 
 **sortField** | **string** | Set SortField | 
 **startRow** | **string** | Set StartRow | 
 **asc** | **bool** | Set Asc | 

### Return type

[**PageVendorResponseDTO**](PageVendorResponseDTO.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: Not defined
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VendorapiSecureMerchantsVendorsSuspendPost

> VendorapiSecureMerchantsVendorsSuspendPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecureVendorStatusRequestDTO(secureVendorStatusRequestDTO).Execute()

This API suspends vendor into system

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
	secureVendorStatusRequestDTO := *openapiclient.NewSecureVendorStatusRequestDTO("VendorId_example", "Reason_example") // SecureVendorStatusRequestDTO | SecureVendorStatusRequestDTO

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.SecureVendorManagementAPI.VendorapiSecureMerchantsVendorsSuspendPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecureVendorStatusRequestDTO(secureVendorStatusRequestDTO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureVendorManagementAPI.VendorapiSecureMerchantsVendorsSuspendPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiVendorapiSecureMerchantsVendorsSuspendPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **secureVendorStatusRequestDTO** | [**SecureVendorStatusRequestDTO**](SecureVendorStatusRequestDTO.md) | SecureVendorStatusRequestDTO | 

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


## VendorapiSecureMerchantsVendorsTimelinePost

> []VendorTimelineResponseListInner VendorapiSecureMerchantsVendorsTimelinePost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecureVendorTimelineRequestDTO(secureVendorTimelineRequestDTO).Execute()

This API gets timeline of particular vendor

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
	secureVendorTimelineRequestDTO := *openapiclient.NewSecureVendorTimelineRequestDTO("VendorId_example") // SecureVendorTimelineRequestDTO | SecureVendorTimelineRequestDTO

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	resp, r, err := apiClient.SecureVendorManagementAPI.VendorapiSecureMerchantsVendorsTimelinePost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecureVendorTimelineRequestDTO(secureVendorTimelineRequestDTO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureVendorManagementAPI.VendorapiSecureMerchantsVendorsTimelinePost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
	// response from `VendorapiSecureMerchantsVendorsTimelinePost`: []VendorTimelineResponseListInner
	fmt.Fprintf(os.Stdout, "Response from `SecureVendorManagementAPI.VendorapiSecureMerchantsVendorsTimelinePost`: %v\n", resp)
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiVendorapiSecureMerchantsVendorsTimelinePostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **secureVendorTimelineRequestDTO** | [**SecureVendorTimelineRequestDTO**](SecureVendorTimelineRequestDTO.md) | SecureVendorTimelineRequestDTO | 

### Return type

[**[]VendorTimelineResponseListInner**](VendorTimelineResponseListInner.md)

### Authorization

[x-api-key](../README.md#x-api-key), [x-app-key](../README.md#x-app-key)

### HTTP request headers

- **Content-Type**: application/json
- **Accept**: application/json

[[Back to top]](#) [[Back to API list]](../README.md#documentation-for-api-endpoints)
[[Back to Model list]](../README.md#documentation-for-models)
[[Back to README]](../README.md)


## VendorapiSecureMerchantsVendorsUnsuspendPost

> VendorapiSecureMerchantsVendorsUnsuspendPost(ctx).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecureVendorStatusRequestDTO(secureVendorStatusRequestDTO).Execute()

This API unsuspends vendor into system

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
	secureVendorStatusRequestDTO := *openapiclient.NewSecureVendorStatusRequestDTO("VendorId_example", "Reason_example") // SecureVendorStatusRequestDTO | SecureVendorStatusRequestDTO

	configuration := openapiclient.NewConfiguration()
	apiClient := openapiclient.NewAPIClient(configuration)
	r, err := apiClient.SecureVendorManagementAPI.VendorapiSecureMerchantsVendorsUnsuspendPost(context.Background()).XApiKey(xApiKey).XAppKey(xAppKey).XVersion(xVersion).Origin(origin).SecureVendorStatusRequestDTO(secureVendorStatusRequestDTO).Execute()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error when calling `SecureVendorManagementAPI.VendorapiSecureMerchantsVendorsUnsuspendPost``: %v\n", err)
		fmt.Fprintf(os.Stderr, "Full HTTP response: %v\n", r)
	}
}
```

### Path Parameters



### Other Parameters

Other parameters are passed through a pointer to a apiVendorapiSecureMerchantsVendorsUnsuspendPostRequest struct via the builder pattern


Name | Type | Description  | Notes
------------- | ------------- | ------------- | -------------
 **xApiKey** | **string** | an authorization header | 
 **xAppKey** | **string** | an authorization header | 
 **xVersion** | **float32** | x-version | 
 **origin** | **string** | origin | 
 **secureVendorStatusRequestDTO** | [**SecureVendorStatusRequestDTO**](SecureVendorStatusRequestDTO.md) | SecureVendorStatusRequestDTO | 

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


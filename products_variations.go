package woocommerce

import (
	"context"
	"net/http"
)

type ProductVariationsServiceInterface interface {
	Create(ctx context.Context, parentID string, variation *ProductVariation) (*ProductVariation, *http.Response, error)
	Get(ctx context.Context, parentID, variationID string) (*ProductVariation, *http.Response, error)
	List(ctx context.Context, parentID string, opts *ListProductVariationParams) ([]ProductVariation, *http.Response, error)
	Update(ctx context.Context, parentID, variationID string, variation *ProductVariation) (*ProductVariation, *http.Response, error)
	Delete(ctx context.Context, parentID, variationID string, opts *DeleteProductParams) (*ProductVariation, *http.Response, error)
	Batch(ctx context.Context, parentID string, opts *BatchProductVariationUpdate) (*BatchProductVariationUpdateResponse, *http.Response, error)
}

// ProductVariations service. Variations only exist nested under a parent
// "variable"-type Product (Product.Type == "variable") -- there is no
// top-level /products/variations endpoint, every method here takes the
// parent product's ID.
type ProductVariationsService struct {
	client HTTPClient
}

// ProductVariation object. Reference: https://woocommerce.github.io/woocommerce-rest-api-docs/#product-variation-properties
type ProductVariation struct {
	ID              int    `json:"id,omitempty"`
	DateCreated     string `json:"date_created,omitempty"`
	DateCreatedGmt  string `json:"date_created_gmt,omitempty"`
	DateModified    string `json:"date_modified,omitempty"`
	DateModifiedGmt string `json:"date_modified_gmt,omitempty"`
	Description     string `json:"description,omitempty"`
	Permalink       string `json:"permalink,omitempty"`
	Sku             string `json:"sku,omitempty"`
	// GlobalUniqueID is WooCommerce core's native "GTIN, UPC, EAN, or ISBN"
	// field (WC 8.0+) -- same as Product.GlobalUniqueID, but per-variation
	// since each variation is its own sellable unit with its own identifier.
	GlobalUniqueID    string             `json:"global_unique_id,omitempty"`
	Price             FlexibleString     `json:"price,omitempty"`
	RegularPrice      FlexibleString     `json:"regular_price,omitempty"`
	// SalePrice is a pointer -- see Product.SalePrice for why.
	SalePrice         *FlexibleString    `json:"sale_price,omitempty"`
	DateOnSaleFrom    string             `json:"date_on_sale_from,omitempty"`
	DateOnSaleFromGmt string             `json:"date_on_sale_from_gmt,omitempty"`
	// DateOnSaleTo is a pointer -- see Product.DateOnSaleTo for why.
	DateOnSaleTo      *string            `json:"date_on_sale_to,omitempty"`
	DateOnSaleToGmt   string             `json:"date_on_sale_to_gmt,omitempty"`
	OnSale            bool               `json:"on_sale,omitempty"`
	Status            string             `json:"status,omitempty"`
	Purchasable       bool               `json:"purchasable,omitempty"`
	Virtual           bool               `json:"virtual,omitempty"`
	Downloadable      bool               `json:"downloadable,omitempty"`
	Downloads         []ProductDownloads `json:"downloads,omitempty"`
	DownloadLimit     int                `json:"download_limit,omitempty"`
	DownloadExpiry    int                `json:"download_expiry,omitempty"`
	TaxStatus         string             `json:"tax_status,omitempty"`
	TaxClass          string             `json:"tax_class,omitempty"`
	ManageStock       bool               `json:"manage_stock,omitempty"`
	StockQuantity     *int               `json:"stock_quantity,omitempty"`
	StockStatus       string             `json:"stock_status,omitempty"`
	Backorders        string             `json:"backorders,omitempty"`
	BackordersAllowed bool               `json:"backorders_allowed,omitempty"`
	Backordered       bool               `json:"backordered,omitempty"`
	Weight            string             `json:"weight,omitempty"`
	Dimensions        *ProductDimensions `json:"dimensions,omitempty"`
	ShippingClass     string             `json:"shipping_class,omitempty"`
	ShippingClassID   int                `json:"shipping_class_id,omitempty"`
	Image             *Image             `json:"image,omitempty"`
	// Attributes selects which of the parent product's declared attribute
	// options this variation represents -- e.g. {Name: "Weight", Option:
	// "367g"}. The value must already be listed in that attribute's Options
	// on the parent Product (see ProductAttributes.Options); WooCommerce
	// rejects a variation attribute value that isn't declared there.
	Attributes []VariationAttribute `json:"attributes,omitempty"`
	MenuOrder  int                  `json:"menu_order,omitempty"`
	MetaData   []MetaData           `json:"meta_data,omitempty"`
}

// VariationAttribute is deliberately distinct from ProductAttributes (which
// declares the full list of possible values on the parent product, with
// Variation:true marking it as one customers pick a variation by) -- this
// is the single Option a specific variation picks from that list.
type VariationAttribute struct {
	ID     int    `json:"id,omitempty"`
	Name   string `json:"name,omitempty"`
	Option string `json:"option,omitempty"`
}

type ListProductVariationParams struct {
	Context string   `url:"context,omitempty"`
	Page    int      `url:"page,omitempty"`
	PerPage int      `url:"per_page,omitempty"`
	Search  string   `url:"search,omitempty"`
	Exclude []int    `url:"exclude,omitempty,comma"`
	Include []int    `url:"include,omitempty,comma"`
	Offset  int      `url:"offset,omitempty"`
	Order   string   `url:"order,omitempty"`
	OrderBy string   `url:"orderby,omitempty"`
	Sku     string   `url:"sku,omitempty"`
	Fields  []string `url:"_fields,omitempty,comma"`
}

type BatchProductVariationUpdate struct {
	Create []ProductVariation `json:"create,omitempty"`
	Update []ProductVariation `json:"update,omitempty"`
	Delete []int              `json:"delete,omitempty"`
}

type BatchProductVariationUpdateResponse struct {
	Create []ProductVariation `json:"create,omitempty"`
	Update []ProductVariation `json:"update,omitempty"`
	Delete []ProductVariation `json:"delete,omitempty"`
}

// Create a product variation. Reference: https://woocommerce.github.io/woocommerce-rest-api-docs/#create-a-product-variation
func (service *ProductVariationsService) Create(ctx context.Context, parentID string, variation *ProductVariation) (*ProductVariation, *http.Response, error) {
	req, err := service.client.NewRequest(ctx, "POST", "/products/"+parentID+"/variations", nil, variation)
	if err != nil {
		return nil, nil, err
	}

	created := new(ProductVariation)
	response, err := service.client.Do(req, created)
	if err != nil {
		return nil, response, err
	}

	return created, response, nil
}

// Get a product variation. Reference: https://woocommerce.github.io/woocommerce-rest-api-docs/#retrieve-a-product-variation
func (service *ProductVariationsService) Get(ctx context.Context, parentID, variationID string) (*ProductVariation, *http.Response, error) {
	req, err := service.client.NewRequest(ctx, "GET", "/products/"+parentID+"/variations/"+variationID, nil, nil)
	if err != nil {
		return nil, nil, err
	}

	variation := new(ProductVariation)
	response, err := service.client.Do(req, variation)
	if err != nil {
		return nil, response, err
	}

	return variation, response, nil
}

// List a product's variations. Reference: https://woocommerce.github.io/woocommerce-rest-api-docs/#list-all-product-variations
func (service *ProductVariationsService) List(ctx context.Context, parentID string, opts *ListProductVariationParams) ([]ProductVariation, *http.Response, error) {
	req, err := service.client.NewRequest(ctx, "GET", "/products/"+parentID+"/variations", opts, nil)
	if err != nil {
		return nil, nil, err
	}

	variations := new([]ProductVariation)
	response, err := service.client.Do(req, variations)
	if err != nil {
		return nil, response, err
	}

	return *variations, response, nil
}

// Update a product variation. Reference: https://woocommerce.github.io/woocommerce-rest-api-docs/#update-a-product-variation
func (service *ProductVariationsService) Update(ctx context.Context, parentID, variationID string, variation *ProductVariation) (*ProductVariation, *http.Response, error) {
	req, err := service.client.NewRequest(ctx, "PUT", "/products/"+parentID+"/variations/"+variationID, nil, variation)
	if err != nil {
		return nil, nil, err
	}

	updated := new(ProductVariation)
	response, err := service.client.Do(req, updated)
	if err != nil {
		return nil, response, err
	}

	return updated, response, nil
}

// Delete a product variation. Reference: https://woocommerce.github.io/woocommerce-rest-api-docs/#delete-a-product-variation
func (service *ProductVariationsService) Delete(ctx context.Context, parentID, variationID string, opts *DeleteProductParams) (*ProductVariation, *http.Response, error) {
	req, err := service.client.NewRequest(ctx, "DELETE", "/products/"+parentID+"/variations/"+variationID, opts, nil)
	if err != nil {
		return nil, nil, err
	}

	variation := new(ProductVariation)
	response, err := service.client.Do(req, variation)
	if err != nil {
		return nil, response, err
	}

	return variation, response, nil
}

// Batch create/update/delete variations under one parent product.
// Reference: https://woocommerce.github.io/woocommerce-rest-api-docs/#batch-update-product-variations
func (service *ProductVariationsService) Batch(ctx context.Context, parentID string, opts *BatchProductVariationUpdate) (*BatchProductVariationUpdateResponse, *http.Response, error) {
	req, err := service.client.NewRequest(ctx, "POST", "/products/"+parentID+"/variations/batch", nil, opts)
	if err != nil {
		return nil, nil, err
	}

	variations := new(BatchProductVariationUpdateResponse)
	response, err := service.client.Do(req, variations)
	if err != nil {
		return nil, response, err
	}

	return variations, response, nil
}

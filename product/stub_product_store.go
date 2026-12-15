package product

type StubProductStore struct {
	products map[string]Product
}

func NewStubProductStore(products ...Product) *StubProductStore {
	store := &StubProductStore{products: make(map[string]Product, len(products))}
	for _, product := range products {
		store.products[product.ID] = product
	}
	return store
}

func (s *StubProductStore) GetProduct(id string) (Product, error) {
	product, ok := s.products[id]
	if !ok {
		return Product{}, ErrorNotFound
	}
	return product, nil
}

func (s *StubProductStore) CreateProduct(product Product) error {
	if _, exists := s.products[product.ID]; exists {
		return ErrIDTaken
	}
	s.products[product.ID] = product
	return nil
}

func (s *StubProductStore) UpdateProduct(product Product) error {
	s.products[product.ID] = product
	return nil
}

func (s *StubProductStore) DeleteProduct(id string) error {
	if _, ok := s.products[id]; !ok {
		return ErrorNotFound
	}
	delete(s.products, id)
	return nil
}

var _ ProductStore = (*StubProductStore)(nil)

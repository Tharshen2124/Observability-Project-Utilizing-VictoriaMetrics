package order

type StubOrderStore struct {
	orders map[string]Order
}

func NewStubOrderStore(orders ...Order) *StubOrderStore {
	store := &StubOrderStore{orders: make(map[string]Order, len(orders))}
	for _, order := range orders {
		store.orders[order.ID] = order
	}
	return store
}

func (s *StubOrderStore) GetOrder(id string) (Order, error) {
	order, ok := s.orders[id]
	if !ok {
		return Order{}, ErrorNotFound
	}
	return order, nil
}

var _ OrderStore = (*StubOrderStore)(nil)

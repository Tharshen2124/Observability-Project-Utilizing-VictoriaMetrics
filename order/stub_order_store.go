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

func (s *StubOrderStore) CreateOrder(order Order) error {
	s.orders[order.ID] = order
	return nil
}

func (s *StubOrderStore) ConfirmOrder(order Order) error {
	order.Status = OrderStatusCompleted
	s.orders[order.ID] = order
	return nil
}

func (s *StubOrderStore) DeleteOrder(id string) error {
	if _, ok := s.orders[id]; !ok {
		return ErrorNotFound
	}
	delete(s.orders, id)
	return nil
}

var _ OrderStore = (*StubOrderStore)(nil)

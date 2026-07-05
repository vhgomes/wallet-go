package accounts

type AccountService struct {
	repo *AccountRepository
}

func NewAccountService(repo *AccountRepository) *AccountService {
	return &AccountService{repo: repo}
}

func (s *AccountService) GetAccount(userID int) (*Account, error) {
	return s.repo.GetAccount(userID)
}

func (s *AccountService) UpdateAccount(account *Account) error {
	return s.repo.UpdateAccount(account)
}

func (s *AccountService) CreateAccount(userID int, balance float64) (*Account, error) {
	return s.repo.CreateAccount(userID, balance)
}

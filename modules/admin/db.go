package admin

type Admin struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"`
	CreatedAt    int64  `json:"created_at"`
}

type Customer struct {
	ID        string `json:"id"`
	Username  string `json:"username"`
	Subdomain string `json:"subdomain"`
	Token     string `json:"token"`
	CreatedAt int64  `json:"created_at"`
}

func (s *Service) insertAdmin(a *Admin) error {
	_, err := s.db.Exec(
		`INSERT INTO admins (id, username, password_hash, created_at)
		 VALUES (?, ?, ?, ?)`,
		a.ID, a.Username, a.PasswordHash, a.CreatedAt,
	)
	return err
}

func (s *Service) getAdminByUsername(username string) (*Admin, error) {
	row := s.db.QueryRow(
		`SELECT id, username, password_hash, created_at
		 FROM admins WHERE username = ?`, username,
	)
	var a Admin
	err := row.Scan(&a.ID, &a.Username, &a.PasswordHash, &a.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *Service) getAdminByID(id string) (*Admin, error) {
	row := s.db.QueryRow(
		`SELECT id, username, password_hash, created_at
		 FROM admins WHERE id = ?`, id,
	)
	var a Admin
	err := row.Scan(&a.ID, &a.Username, &a.PasswordHash, &a.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *Service) adminUsernameExists(username string) (bool, error) {
	return s.db.Exists(`SELECT 1 FROM admins WHERE username = ? LIMIT 1`, username)
}

func (s *Service) countAdmins() (int64, error) {
	return s.db.Count(`SELECT count(*) FROM admins`)
}

func (s *Service) insertCustomer(c *Customer) error {
	_, err := s.db.Exec(
		`INSERT INTO customers (id, username, subdomain, token, created_at)
		 VALUES (?, ?, ?, ?, ?)`,
		c.ID, c.Username, c.Subdomain, c.Token, c.CreatedAt,
	)
	return err
}

func (s *Service) customerUsernameExists(username string) (bool, error) {
	return s.db.Exists(`SELECT 1 FROM customers WHERE username = ? LIMIT 1`, username)
}

func (s *Service) subdomainExists(subdomain string) (bool, error) {
	return s.db.Exists(`SELECT 1 FROM customers WHERE subdomain = ? LIMIT 1`, subdomain)
}

func (s *Service) listCustomers() ([]*Customer, error) {
	rows, err := s.db.Query(
		`SELECT id, username, subdomain, token, created_at
		 FROM customers ORDER BY created_at ASC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*Customer
	for rows.Next() {
		var c Customer
		if err := rows.Scan(&c.ID, &c.Username, &c.Subdomain, &c.Token, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &c)
	}
	return out, rows.Err()
}

func (s *Service) getCustomerByID(id string) (*Customer, error) {
	row := s.db.QueryRow(
		`SELECT id, username, subdomain, token, created_at
		 FROM customers WHERE id = ?`, id,
	)
	var c Customer
	err := row.Scan(&c.ID, &c.Username, &c.Subdomain, &c.Token, &c.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Service) GetCustomerByToken(token string) (*Customer, error) {
	row := s.db.QueryRow(
		`SELECT id, username, subdomain, token, created_at
		 FROM customers WHERE token = ?`, token,
	)
	var c Customer
	err := row.Scan(&c.ID, &c.Username, &c.Subdomain, &c.Token, &c.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *Service) deleteCustomer(id string) error {
	_, err := s.db.Exec(`DELETE FROM customers WHERE id = ?`, id)
	return err
}
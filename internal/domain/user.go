package domain

// User representa los datos del usuario que Go extrae del JWT de Django.
// Go no gestiona usuarios — solo lee el user_id del token emitido por Django.
type User struct {
	ID    string
	Email string
}

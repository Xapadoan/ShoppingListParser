package domain

type IServeHttp interface {
	RegisterRoute(routes Route)
	Start(address string)
}

package pkg

type I1 interface {
	Run()
}

type I2 interface {
	readPump()
	writePump()
}

var (
	H__hub__     I1
	C__clients__ I2
)

package helloworld

const englishHelloPrefix = "Hello, "
const spanishHelloPrefix = "Hola, "
const frenchHelloPrefix = "Bonjour, "

func Hello(name, lang string) string {
	if name == "" {
		name = "anon"
	}
	prefix := englishHelloPrefix
	switch lang {
	case "ES":
		prefix = spanishHelloPrefix
	case "FR":
		prefix = frenchHelloPrefix
	}
	return prefix + name
}

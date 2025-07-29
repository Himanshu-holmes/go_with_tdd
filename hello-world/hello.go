package main

const (
	// language
 spanish = "Spanish"
 french = "French"
//    language prefix
 englishHelloPrefix = "Hello, "
 spanishHelloPrefix = "Hola, "
 frenchHelloPrefix = "Bonjour, "
)

func HelloWorld(name string) string {
	if name == "" {
		name = "World"
	}
	return englishHelloPrefix+name
}
func Hello(name, language string) string {
	if name == "" {
		name = "World"
	}
	prefix := englishHelloPrefix
	switch language {
	case spanish:
		prefix = spanishHelloPrefix
	case french:
		prefix = frenchHelloPrefix
	
	}
	return prefix+name
}

func greetingPrefix(language string)(prefix string){
	switch language {
	case spanish:
		prefix = spanishHelloPrefix
	case french:
		prefix = frenchHelloPrefix
	
	}
	return
}
// func main() {
// 	HelloWorld()
// }

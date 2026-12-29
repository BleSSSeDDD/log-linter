package test

import . "log"

func imports() {
	Println("Started") // want "лог-сообщение должно начинаться со строчной буквы"
	Print("token")     // want "аргумент лога содержит потенциально чувствительные данные"
	Print := func(string) {}
	Print("Started")
}

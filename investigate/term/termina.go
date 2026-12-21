package main

import (
	"os"

	"golang.org/x/term"
)
func main() {
	println("STDIN is terminal? ", term.IsTerminal(int(os.Stdin.Fd())));
	println("STDOUT is terminal? ", term.IsTerminal(int(os.Stdout.Fd())));
	println("STDERR is terminal? ", term.IsTerminal(int(os.Stderr.Fd())));
}
/*****
#include <windows.h>
#include <stdio.h>

HANDLE hStdin;
DWORD fdwSaveOldMode;

void ErrorExit(LPCSTR) {
	printf("Error\n");
	ExitProcess(0);
}

void KeyEventProc(KEY_EVENT_RECORD) {
	printf("Key event\n");
}

void MouseEventProc(MOUSE_EVENT_RECORD) {
	printf("Mouse event\n");
}

void ResizeEventProc(WINDOW_BUFFER_SIZE_RECORD wbsr) {
	printf("Resize event: %d columns, %d rows\n", wbsr.dwSize.X, wbsr.dwSize.Y);
	// Здесь можно обновить размер буфера или перерисовать содержимое
}

int main() {
	DWORD cNumRead, fdwMode, i;
	INPUT_RECORD irInBuf[128];
	int counter = 0;

	// Получаем handle на стандартный входной буфер
	hStdin = GetStdHandle(STD_INPUT_HANDLE);
	if( hStdin == INVALID_HANDLE_VALUE ) ErrorExit("GetStdHandle");

	// Сохраняем текущий режим, чтобы восстановить его при выходе
	if( !GetConsoleMode(hStdin, &fdwSaveOldMode) ) ErrorExit("GetConsoleMode");

	// Включаем обработку событий окна и мыши, отключаем быстрый режим
	fdwMode = (ENABLE_WINDOW_INPUT | ENABLE_MOUSE_INPUT | ENABLE_EXTENDED_FLAGS) & ~ENABLE_QUICK_EDIT_MODE;
	if( !SetConsoleMode(hStdin, fdwMode) ) ErrorExit("SetConsoleMode");

	// Цикл для обработки событий
	while( counter++ <= 100 ) {
		// Читаем события из буфера
		if( !ReadConsoleInput(
					hStdin,    // handle to input buffer
					irInBuf,   // buffer to read into
					128,       // size of read buffer
					&cNumRead) // number of records read
		) ErrorExit("ReadConsoleInput");

		// Обрабатываем каждое событие
		for (i = 0; i < cNumRead; i++) {
			switch (irInBuf[i].EventType) {
			case KEY_EVENT:
				KeyEventProc(irInBuf[i].Event.KeyEvent);
				break;
			case MOUSE_EVENT:
				MouseEventProc(irInBuf[i].Event.MouseEvent);
				break;
			case WINDOW_BUFFER_SIZE_EVENT:
				ResizeEventProc(irInBuf[i].Event.WindowBufferSizeEvent);
				break;
			case FOCUS_EVENT:
			case MENU_EVENT:
					// Игнорируем эти события
					break;
			default:
				ErrorExit("Unknown event type");
				break;
			}
		}
	}

	// Восстанавливаем исходный режим ввода
	SetConsoleMode(hStdin, fdwSaveOldMode);
	return 0;
}
*/

#include <iostream>

using namespace std;

/* Это многострочный комментарий
   описывающий функцию сортировки пузырьком */
void bubbleSort(int arr[], int n) {
    bool swapped = true; // флаг обмена
    int i = 0;           // счётчик проходов
    while (swapped && i < n - 1) {   // логическое И
        swapped = false;
        for (int j = 0; j < n - 1 - i; j++) {
            if (arr[j] > arr[j + 1]) {
                int temp = arr[j]; // временная переменная
                arr[j] = arr[j + 1];
                arr[j + 1] = temp;
                swapped = true;
            }
        }
        i++;
    }
}






// Функция вывода массива с проверкой чётности
void printArray(int arr[], int n) {
    cout << "Массив: ";
    for (int i = 0; i < n; i++) {
        if (arr[i] % 2 == 0) { // если чётное
            cout << arr[i] << "(чёт) ";
        } else {
            cout << arr[i] << "(нечёт) ";
        }
    }
    cout << endl;
}

int main() {
    int size = 10;
    int numbers[10] = {10, 9, 8, 7, 6, 1, 2, 3, 4, 5};
    
    bubbleSort(numbers, size);   // вызов сортировки
    printArray(numbers, size);
    
    return 0;
}
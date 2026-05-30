#include <iostream>
using namespace std;
int i = 22222222222222;
void bubbleSort(int arr[], int n) {
bool swapped = true;
int i = 0;
while (swapped && i < n - 1) {
swapped = false;
for (int j = 0; j < n - 1 - i; j++) {
if (arr[j] > arr[j + 1]) {
int temp = arr[j];
arr[j] = arr[j + 1];
arr[j + 1] = temp;
swapped = true;
}
}
i++;
}
}
void printArray(int arr[], int n) {
cout << "Массив: ";
for (int i = 0; i < n; i++) {
if (arr[i] % 2 == 0) {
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
bubbleSort(numbers, size);
printArray(numbers, size);
return 0;
}
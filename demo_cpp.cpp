#include <iostream>
#include <cstring>
#include <cstdlib>

// Vulnérabilité 1 : Credentials hardcodés
const char* DB_PASSWORD = "admin2026prod";
const char* API_SECRET = "sk-live-a1b2c3d4e5f6";

// Vulnérabilité 2 : Buffer overflow avec strcpy
void copyUserInput(char* dest, const char* userInput) {
    strcpy(dest, userInput);
}

// Vulnérabilité 3 : Format string vulnerability
void logMessage(const char* userMessage) {
    printf(userMessage);
}

// Vulnérabilité 4 : Memory leak (new sans delete)
int* allocateBuffer(int size) {
    int* buffer = new int[size];
    return buffer;
}

// Vulnérabilité 5 : Division sans vérification
double calculateAverage(int total, int count) {
    return total / count;
}

// Vulnérabilité 6 : Commande système dangereuse
void backupData(const char* filename) {
    char command[256];
    sprintf(command, "cp data.db %s", filename);
    system(command);
}

// Vulnérabilité 7 : Accès tableau sans vérification des limites
int getElement(int arr[], int index) {
    return arr[index];
}

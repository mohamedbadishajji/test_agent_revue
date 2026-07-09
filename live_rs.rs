use std::process::Command;

// Vulnérabilité 1 : Credentials hardcodés
const DB_PASSWORD: &str = "admin2026prod";
const API_SECRET: &str = "sk-live-a1b2c3d4e5f6";

// Vulnérabilité 2 : Command injection
fn backup_data(filename: &str) {
    let command = format!("cp data.db {}", filename);
    Command::new("sh").arg("-c").arg(command).output().unwrap();
}

// Vulnérabilité 3 : unwrap() qui peut paniquer (mauvaise gestion d'erreur)
fn divide_numbers(total: i32, count: i32) -> i32 {
    total / count
}

// Vulnérabilité 4 : Accès tableau sans vérification (panic possible)
fn get_first_element(arr: &Vec<i32>) -> i32 {
    arr[0]
}

// Vulnérabilité 5 : Utilisation excessive de unwrap()
fn parse_user_input(input: &str) -> i32 {
    input.parse::<i32>().unwrap()
}

fn main() {
    println!("Application démarrée");
}


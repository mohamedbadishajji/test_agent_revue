import os
import pickle
import hashlib

# Vulnérabilité 1 : Credentials hardcodés
API_SECRET_KEY = "sk-prod-a1b2c3d4e5f6"
DATABASE_PASSWORD = "admin2026"

# Vulnérabilité 2 : Injection SQL
def get_user_by_name(username):
    query = "SELECT * FROM users WHERE name = '" + username + "'"
    return query

# Vulnérabilité 3 : Division sans vérification
def calculate_average_score(total, count):
    return total / count

# Vulnérabilité 4 : Désérialisation non sécurisée
def load_user_session(session_data):
    return pickle.loads(session_data)

# Vulnérabilité 5 : Cryptographie faible
def hash_user_password(password):
    return hashlib.md5(password.encode()).hexdigest()

# Vulnérabilité 6 : Accès index sans vérification
def get_first_result(results_list):
    return results_list[0]

# Vulnérabilité 7 : Commande système dangereuse
def backup_database(filename):
    os.system("cp database.db " + filename)

defmodule Demo do
  # Vulnérabilité 1 : Credentials hardcodés
  @db_password "admin2026prod"
  @api_secret "sk-live-a1b2c3d4e5f6"

  # Vulnérabilité 2 : Injection de commande système
  def backup_data(filename) do
    System.cmd("sh", ["-c", "cp data.db " <> filename])
  end

  # Vulnérabilité 3 : Division sans vérification
  def calculate_average(total, count) do
    total / count
  end

  # Vulnérabilité 4 : Accès liste sans vérification des limites
  def get_first_element(list) do
    Enum.at(list, 0)
  end
end

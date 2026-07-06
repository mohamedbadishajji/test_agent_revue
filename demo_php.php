<?php

// Vulnérabilité 1 : Credentials hardcodés
$db_password = "admin2026prod";
$api_secret = "sk-live-a1b2c3d4e5f6";

// Vulnérabilité 2 : Injection SQL
function getUserByName($username) {
    $query = "SELECT * FROM users WHERE name = '" . $username . "'";
    return $query;
}

// Vulnérabilité 3 : XSS - affichage direct sans échappement
function displayComment($comment) {
    echo $comment;
}

// Vulnérabilité 4 : Inclusion de fichier dangereuse
function loadPage($page) {
    include($page . ".php");
}

// Vulnérabilité 5 : Fonction obsolète et non sécurisée
function connectDatabase($host, $user, $pass) {
    $link = mysql_connect($host, $user, $pass);
    return $link;
}

// Vulnérabilité 6 : Division sans vérification
function calculateAverage($total, $count) {
    return $total / $count;
}

// Vulnérabilité 7 : eval() avec entrée utilisateur
function processFormula($formula) {
    eval("\$result = " . $formula . ";");
    return $result;
}

?>

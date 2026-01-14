package main

import (
	"fmt"
	"html/template"
	"net/http"
)

func main() {
	// Servir les fichiers statiques (images, CSS, JS)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Rediriger la racine vers Page accueil
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/accueil", http.StatusSeeOther)
	})

	// Fonction pour afficher la Page accueil
	http.HandleFunc("/accueil", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("accueil.html")
		if err != nil {
			http.Error(w, "Erreur de chargement de la page", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
	})

	// Fonction pour afficher la Page partenaire
	http.HandleFunc("/partenaire", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("partenaire.html")
		if err != nil {
			http.Error(w, "Erreur de chargement de la page", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
	})

	// Fonction pour afficher la Page projet
	http.HandleFunc("/projet", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("projet.html")
		if err != nil {
			http.Error(w, "Erreur de chargement de la page", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
	})

	// Fonction pour afficher la Page àpropos
	http.HandleFunc("/àpropos", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("propos.html")
		if err != nil {
			http.Error(w, "Erreur de chargement de la page", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
	})

	// Fonction pour afficher la Page contact
	http.HandleFunc("/contact", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("contact.html")
		if err != nil {
			http.Error(w, "Erreur de chargement de la page", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
	})

	// Fonction pour afficher la Page service
	http.HandleFunc("/service", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("service.html")
		if err != nil {
			http.Error(w, "Erreur de chargement de la page", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
	})

	// Fonction pour afficher la Page electricite
	http.HandleFunc("/electricite", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("electricite.html")
		if err != nil {
			http.Error(w, "Erreur de chargement de la page", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
	})
	// Fonction pour afficher la Page batiment
	http.HandleFunc("/batiment", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("batiment.html")
		if err != nil {
			http.Error(w, "Erreur de chargement de la page", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
	})
	// Fonction pour afficher la Page genie
	http.HandleFunc("/geniecivil", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("geniecivil.html")
		if err != nil {
			http.Error(w, "Erreur de chargement de la page", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
	})

	// Fonction pour afficher la Page residence
	http.HandleFunc("/residence", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("residence.html")
		if err != nil {
			http.Error(w, "Erreur de chargement de la page", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
	})
	// Fonction pour afficher la Page echangeur
	http.HandleFunc("/echangeur", func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("echange.html")
		if err != nil {
			http.Error(w, "Erreur de chargement de la page", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
	})
	// Lancer le serveur
	fmt.Println("Serveur démarré sur http://localhost:8080")

	http.ListenAndServe(":8080", nil)
}

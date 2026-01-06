package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	// Servir archivos estáticos (imágenes, CSS, etc.)
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	//rutas principales
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/whatsapp", whatsappHandler)

	if _, err := os.Stat("./static/logo.png"); os.IsNotExist(err) {
		fmt.Println("⚠️  No encuentro ./static/logo.png")
	} else {
		fmt.Println("✅ logo.png encontrado correctamente")
	}
	fmt.Println("Servidor corriendo en http://localhost:8080")

	http.ListenAndServe(":8080", nil)
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	html := `
	<!DOCTYPE html>
	<html lang="es">
	<head>
	  <meta charset="UTF-8">
	  <meta name="viewport" content="width=device-width, initial-scale=1.0">
	  <title> GYB - Gasista matriculado</title>
	  <style>
	    body { font-family: Arial, sans-serif; margin: 0; color: #333; background-color: #f7f7f7; }
	    header { background: #2e0402ff; color: white; padding: 30px; text-align: center; }
	    section { padding: 20px; max-width: 800px; margin: auto; }
	    h2 { color: #2e0402ff; }
	    .servicios ul { list-style: none; padding: 0; }
	    .servicios li { margin-bottom: 10px; background: white; padding: 10px; border-radius: 8px; box-shadow: 0 1px 4px rgba(0,0,0,0.1); }
	    .contacto { text-align: center; padding: 40px 20px; }
	    .btn-whatsapp {
	      background-color: #25D366;
	      color: white;
	      padding: 15px 25px;
	      border: none;
	      border-radius: 50px;
	      font-size: 18px;
	      text-decoration: none;
	      display: inline-block;
	      transition: background 0.3s;
	    }
		  .logo {
  width: 80px;
  height: auto;
  vertical-align: middle;
  margin-bottom: 10px;
}



	    .btn-whatsapp:hover { background-color: #1ebe5d; }
		.galeria { text-align: center; margin-top: 30px; }
	    .galeria img {
	      width: 250px;
	      height: auto;
	      margin: 10px;
	      border-radius: 10px;
	      box-shadow: 0 2px 6px rgba(0,0,0,0.2);
	    }

	
	  </style>
	</head>
	<body>

	<header>
	 <img src="/static/logo.png" alt="Logo del Gasista" class="logo">
	  <h1> Gasista Matriculado </h1>
	  <p> Gonzalo Albornoz Matrícula N° 35420 </p>
	  
	</header>

	<section class="servicios">
	  <h2>Servicios</h2>
	  <ul>
	    <li>Instalaciones de gas nuevas</li>
	    <li>Reparaciones y detección de fugas</li>
	    <li>Certificados y habilitaciones</li>
	    <li>Plomeria</li>
		<li>Albañileria</li>
		<li>Trabajos de altura</li>
		<li>Electricidad</li>
		<li>Impremeabilidad (membrana y pintura)</li>
	  </ul>
	</section>

	<section class="galeria">
	  <h2> Algunos trabajos realizados</h2>
	  <img src="/static/foto1.png" alt="">
	  <img src="/static/foto2.png" alt="">
	  <img src="/static/foto3.png" alt="">
	  <img src="/static/foto4.png" alt="">
	</section>

	<section class="contacto">
	  <h2>Contactame por WhatsApp</h2>
	  <p>Atiendo en Gran Buenos Aires y Capital federal.</p>
	  <a class="btn-whatsapp" href="/whatsapp">📱 Enviar mensaje por WhatsApp</a>
	</section>
   
	<section class="comentarios">
	  <h2>Dejá tu comentario</h2>
	 <script src="https://utteranc.es/client.js"
        repo="CamilaaAlb/gasistaMatriculadoPage"
        issue-term="url"
        label="comentarios"
        theme="github-light"
        crossorigin="anonymous"
        async>
</script>
</section>

	</body>
	</html>
	`
	fmt.Fprint(w, html)
}

// whatsappHandler redirige al enlace de WhatsApp
func whatsappHandler(w http.ResponseWriter, r *http.Request) {
	numero := "5491125184130"
	mensaje := "Hola Gonzalo! Vi tu página y quisiera pedir un presupuesto"
	url := fmt.Sprintf("https://wa.me/%s?text=%s", numero, mensaje)
	http.Redirect(w, r, url, http.StatusSeeOther)
}

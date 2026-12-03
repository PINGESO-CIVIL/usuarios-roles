# Rotación de la llave de firma

La llave privada firma todos los JWT del servicio. Si se filtra, cualquiera puede fabricar
tokens válidos para todos los servicios, así que hay que cambiarla de inmediato. También
conviene cambiarla de vez en cuando aunque no haya pasado nada.

## Cómo se protege

- La llave entra solo por archivo, con `JWT_LLAVE_PRIVADA_ARCHIVO`. Nunca va en una variable
  de entorno, en el repositorio ni en la imagen.
- `.secretos/` y los archivos `*.pem` están en `.gitignore` y en `.dockerignore`.
- Los demás servicios solo conocen la llave pública, que leen de `/.well-known/jwks.json`.

## Pasos para rotarla

1. Generar una llave nueva en otro archivo:

   ```bash
   openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out .secretos/jwt-nueva.pem
   ```

2. Apuntar `JWT_LLAVE_PRIVADA_ARCHIVO` al archivo nuevo, o reemplazar el archivo anterior por
   el nuevo.
3. Reiniciar la API:

   ```bash
   docker compose up -d backend
   ```

4. Revisar que el `kid` del JWKS cambió:

   ```bash
   curl -s http://localhost:5161/.well-known/jwks.json
   ```

5. Borrar el archivo de la llave anterior. Si se filtró, avisar a los otros grupos.

## Qué pasa después

- El JWKS publica solo la llave nueva, con otro `kid`.
- Los tokens firmados con la llave anterior dejan de servir de inmediato, en este servicio y en
  los demás. Los usuarios tienen que volver a iniciar sesión. Si la llave se filtró, eso es lo
  que se busca: los tokens falsos también dejan de servir.
- Los otros servicios no tienen que hacer nada. `keyfunc` vuelve a descargar el JWKS cuando ve
  un `kid` que no conoce.

`TestRotacionDeLlave` (`internal/service/tokens`) comprueba que, después de cambiar el
archivo, el JWKS trae solo el `kid` nuevo, que los tokens nuevos se validan y que los firmados
con la llave anterior se rechazan.

# Pulido de tarjetas de Inicio
- Metadatos concisos: álbum → título y artista; artista → nombre y número de canciones. Las vistas específicas de biblioteca mantienen sus metadatos.
- Títulos alineados arriba, con dos líneas reservadas y altura tipográfica explícita. Carátulas cuadradas y circulares preservadas.
- Play discreto, legible sobre la portada y acentuado al pasar el puntero o enfocar el control. Una invalidación adicional solo si cambia el estado de interacción del botón.
- Pruebas: metadatos, geometría, entrada/salida del puntero sin iniciar reproducción, botones de play sin abrir el detalle, fixture visual sintético a 1600×900 y 900×560, suite Go y vet superados.
- SHA-256 candidato: EBFDF4DD131D31C32203A556B35D09A92FDBACDACD132387061733AA42480076. Sin dependencias ni temporizadores nuevos.

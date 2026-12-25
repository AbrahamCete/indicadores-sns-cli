// This table was extracted from the live /main and /export/data responses on 25 December 2026.

package inclasns

// groups are the headings of the indicator menu, in its order.
var groups = []group{
	{"Salud", "Bienestar"},
	{"Salud", "Enfermedad"},
	{"Salud", "Mortalidad"},
	{"Determinantes sociales de la salud", "Determinantes socioeconómicos"},
	{"Determinantes sociales de la salud", "Estilos de vida"},
	{"Determinantes sociales de la salud", "Determinantes medioambientales"},
	{"Sistema sanitario", "Efectividad / adecuación"},
	{"Sistema sanitario", "Seguridad"},
	{"Sistema sanitario", "Experiencia del paciente"},
	{"Sistema sanitario", "Accesibilidad"},
	{"Sistema sanitario", "Uso/Recursos"},
	{"Sistema sanitario", "Coste/gasto"},
}

// catalogue holds the 186 published indicators, in the order of the menu.
var catalogue = []Entry{
	{ID: 1, Code: "1000", group: 0, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},         // Esperanza de vida al nacer
	{ID: 2, Code: "1010", group: 0, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},        // Esperanza de vida a los 65 años
	{ID: 5, Code: "1040", group: 0, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},        // Años de vida saludable al nacer
	{ID: 6, Code: "1050", group: 0, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},         // Años de vida saludable a los 65 años
	{ID: 10, Code: "1090", group: 0, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},       // Índice de calidad de vida infantil relacionada con la salud
	{ID: 7, Code: "1060", group: 0, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},        // Porcentaje de población con valoración positiva de su estado de salud
	{ID: 9, Code: "1080", group: 0, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},        // Porcentaje de población adulta en riesgo de mala salud mental
	{ID: 8, Code: "1070", group: 0, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},         // Porcentaje de población de 65 años y más años con valoración positiva de su estado de salud
	{ID: 308, Code: "1020", group: 0, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Limitación para la realización de actividades relacionadas con el hogar en 65 y más años
	{ID: 309, Code: "1030", group: 0, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Dificultad para la movilidad en 65 y más años
	{ID: 311, Code: "1100", group: 0, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Deterioro cognitivo en 65 y más años
	{ID: 388, Code: "1315", group: 1, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Prevalencia registrada de Cardiopatía isquémica en población adulta, ajustada por edad
	{ID: 389, Code: "1335", group: 1, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Prevalencia registrada de hipertensión arterial en población general, ajustada por edad
	{ID: 390, Code: "1345", group: 1, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Prevalencia registrada de diabetes mellitus en población general, ajustada por edad
	{ID: 391, Code: "1382", group: 1, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Prevalencia registrada de EPOC en población adulta, ajustada por edad
	{ID: 392, Code: "1375", group: 1, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Prevalencia registrada de Trastornos Mentales en población general, ajustada por edad
	{ID: 393, Code: "1395", group: 1, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Prevalencia registrada de síndromes dolorosos de columna vertebral en población generaL, ajustada por edad
	{ID: 29, Code: "1320", group: 1, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},       // Incidencia de tuberculosis por 100 000 hab.
	{ID: 30, Code: "1330", group: 1, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},       // Incidencia de nuevos diagnósticos de VIH
	{ID: 378, Code: "1940", group: 1, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Número de víctimas no mortales de accidente de tráfico
	{ID: 212, Code: "1970", group: 1, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Incidencia de accidentes de trabajo
	{ID: 315, Code: "1470", group: 1, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Tasa bruta de hospitalización por infarto agudo de miocardio, por 10 000 hab.
	{ID: 316, Code: "1480", group: 1, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Tasa bruta de hospitalización por enfermedades cerebrovasculares, por 10 000 hab.
	{ID: 35, Code: "1460", group: 1, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},       // Tasa ajustada de hospitalización por Insuficiencia cardíaca congestiva por 10 000 hab
	{ID: 204, Code: "1400", group: 1, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Tasa ajustada de hospitalización por infarto agudo de miocardio, por 10 000 hab.
	{ID: 205, Code: "1410", group: 1, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Tasa ajustada de hospitalización por enfermedades cerebrovasculares, por 10 000 hab.
	{ID: 209, Code: "1450", group: 1, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Tasa ajustada de hospitalización por enfermedad hipertensiva por 10 000 hab
	{ID: 207, Code: "1430", group: 1, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Tasa ajustada de hospitalización por EPOC por 10 000 hab.
	{ID: 208, Code: "1440", group: 1, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Tasa ajustada de hospitalización por diabetes mellitus por 10 000 hab.
	{ID: 206, Code: "1420", group: 1, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Tasa ajustada de hospitalización por asma, por 10 000 hab.
	{ID: 12, Code: "1130", group: 2, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},        // Tasa de mortalidad ajustada por edad por cardiopatía isquémica por 100 000 hab.
	{ID: 13, Code: "1140", group: 2, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},       // Tasa de mortalidad ajustada por edad, por enfermedad cerebrovascular por 100 000 hab.
	{ID: 14, Code: "1150", group: 2, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},       // Tasa de mortalidad ajustada por edad por cáncer, por 100 000 hab.
	{ID: 15, Code: "1160", group: 2, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},       // Tasa de mortalidad ajustada por edad por enfermedad pulmonar obstructiva crónica, por 100 000 hab.
	{ID: 18, Code: "1190", group: 2, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},        // Tasa de mortalidad ajustada por edad por diabetes mellitus, por 100 000 hab.
	{ID: 17, Code: "1180", group: 2, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},       // Tasa de mortalidad ajustada por edad por enfermedad crónica del hígado, por 100 000 hab.
	{ID: 20, Code: "1210", group: 2, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},        // Tasa de mortalidad ajustada por edad por suicidio, por 100 000 hab.
	{ID: 16, Code: "1170", group: 2, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},       // Tasa de mortalidad ajustada por edad por neumonía e influenza, por 100 000 hab.
	{ID: 27, Code: "1290", group: 2, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},       // Tasa de mortalidad infantil por 1000 nacidos vivos
	{ID: 23, Code: "1250", group: 2, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},       // Tasa de mortalidad prematura por cardiopatía isquémica, ajustada por edad, por 100 000 hab.
	{ID: 25, Code: "1270", group: 2, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},       // Tasa de mortalidad prematura por enfermedad vascular cerebral, ajustada por edad, por 100 000 hab.
	{ID: 22, Code: "1240", group: 2, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},        // Tasa de mortalidad prematura por cáncer, ajustada por edad, por 100 000 hab
	{ID: 26, Code: "1280", group: 2, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},       // Tasa de mortalidad prematura por EPOC, ajustada por edad, por 100 000 hab.
	{ID: 24, Code: "1260", group: 2, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},       // Tasa de mortalidad prematura por diabetes mellitus, ajustada por edad, por 100 000 hab.
	{ID: 211, Code: "1960", group: 2, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Número de víctimas mortales de accidentes de tráfico
	{ID: 201, Code: "0100", group: 3, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Tasa de natalidad por 1000 habitantes
	{ID: 198, Code: "0000", group: 3, KeyIndicator: true, Sex: sexTotalOnly, NationalOnly: false},   // Índice de dependencia
	{ID: 199, Code: "0010", group: 3, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Índice de dependencia juvenil
	{ID: 200, Code: "0020", group: 3, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Índice de dependencia en 65 y más años
	{ID: 215, Code: "2310", group: 3, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Proporción de población de 25 a 64 años con nivel de estudios de 1º Etapa de educación secundaria o inferior
	{ID: 317, Code: "0030", group: 3, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Tasa de desempleo total
	{ID: 318, Code: "0040", group: 3, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Tasa de desempleo en menores de 25 años
	{ID: 216, Code: "2320", group: 3, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Porcentaje de población de clase social baja
	{ID: 386, Code: "0070", group: 3, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Ingresos medios por persona en menores de 16 años (euros) (infantiles)
	{ID: 387, Code: "0080", group: 3, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Ingresos medios por persona en 16 y más años (euros) (adultos)
	{ID: 384, Code: "0090", group: 3, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Tasa de riesgo de pobreza o exclusión social en menores de 16 años (AROPE infantil)
	{ID: 385, Code: "0110", group: 3, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Tasa de riesgo de pobreza o exclusión social en 16 y más años (AROPE adultos)
	{ID: 36, Code: "2010", group: 4, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},        // Prevalencia de consumo de tabaco en población adulta
	{ID: 371, Code: "2020", group: 4, KeyIndicator: false, Sex: sexSplit, NationalOnly: true},       // Prevalencia de consumo diario de tabaco en jóvenes
	{ID: 37, Code: "2030", group: 4, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},       // Porcentaje de bebedores de riesgo de alcohol
	{ID: 372, Code: "2000", group: 4, KeyIndicator: true, Sex: sexSplit, NationalOnly: true},        // Consumo intensivo de alcohol al menos una vez al mes en los últimos 12 meses en jóvenes
	{ID: 44, Code: "2100", group: 4, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},       // Porcentaje de consumidores de cánnabis en escolares adolescentes de 14 a 18 años
	{ID: 52, Code: "2180", group: 4, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},       // Prevalencia de obesidad en población de 18 y mas años
	{ID: 53, Code: "2190", group: 4, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},        // Prevalencia de obesidad en población infantil
	{ID: 54, Code: "2200", group: 4, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},       // Prevalencia de sedentarismo en población adulta
	{ID: 373, Code: "2210", group: 4, KeyIndicator: true, Sex: sexSplit, NationalOnly: true},        // Prevalencia de sedentarismo en jóvenes
	{ID: 376, Code: "2240", group: 4, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Consumo diario de frutas y/o verduras en adultos
	{ID: 377, Code: "2250", group: 4, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Consumo diario de frutas y/o verduras en jóvenes
	{ID: 55, Code: "2500", group: 4, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},   // Porcentaje de recién nacidos a término con bajo peso
	{ID: 321, Code: "2400", group: 5, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Porcentaje de población que recibe suministro con Cobertura del Sistema Nacional de Aguas de Consumo
	{ID: 322, Code: "2410", group: 5, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Porcentaje de la población que declara que el ruido procedente del exterior de su vivienda es molesto
	{ID: 324, Code: "2420", group: 5, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Porcentaje de la población que declara escasez de zonas verdes en el entorno de su vivienda
	{ID: 325, Code: "7000", group: 6, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Control de PAS y PAD en pacientes con registro de hipertensión arterial
	{ID: 326, Code: "7010", group: 6, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Pacientes con fibrilación auricular anticoagulados de 65 y más años con INR entre 1,8 y 3,4
	{ID: 327, Code: "7080", group: 6, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Pacientes con diabetes mellitus con hemoglobina glicosilada <7,5%
	{ID: 232, Code: "7520", group: 6, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Incidencia de gripe por cada 100 000 hab.
	{ID: 231, Code: "7510", group: 6, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Incidencia de tosferina por cada 100 000 hab.
	{ID: 235, Code: "7550", group: 6, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Incidencia de sarampión por cada 100 000 hab.
	{ID: 275, Code: "7038", group: 6, KeyIndicator: true, Sex: sexWomenOnly, NationalOnly: false},   // Tasa de cesáreas (Hospitales SNS)
	{ID: 62, Code: "3160", group: 6, KeyIndicator: false, Sex: sexWomenOnly, NationalOnly: false},   // Incidencia de interrupciones voluntarias del embarazo en menores de 20 años
	{ID: 118, Code: "7060", group: 6, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Porcentaje de cirugía conservadora en cáncer de mama (Hospitales SNS)
	{ID: 330, Code: "7160", group: 6, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Tasa de hospitalización por complicaciones agudas en pacientes diabéticos en el Sistema Nacional de Salud
	{ID: 119, Code: "7070", group: 6, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Porcentaje de pacientes con fractura de cadera intervenidos en las primeras 48 horas (Hospitales SNS)
	{ID: 101, Code: "5870", group: 6, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Tasa de colecistectomía por 10 000 hab (Hospitales SNS)
	{ID: 114, Code: "7020", group: 6, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Porcentaje de colecistectomía por laparoscopia (Hospitales SNS)
	{ID: 226, Code: "7120", group: 6, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Porcentaje de reingresos urgentes tras cirugía programada (Hospitales SNS)
	{ID: 225, Code: "7110", group: 6, KeyIndicator: true, Sex: sexTotalOnly, NationalOnly: false},   // Porcentaje global de reingresos en hospitales de agudos (SNS)
	{ID: 228, Code: "7140", group: 6, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Porcentaje de reingresos urgentes psiquiátricos (Hospitales SNS)
	{ID: 331, Code: "7170", group: 6, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Mortalidad intrahospitalaria. Accidente cerebrovascular hemorrágico en el Sistema Nacional de Salud
	{ID: 332, Code: "7180", group: 6, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Mortalidad intrahospitalaria. Accidente cerebrovascular isquémico en el Sistema Nacional de Salud
	{ID: 139, Code: "7400", group: 6, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: true},   // Supervivencia del paciente al año tras el trasplante pulmonar (%)
	{ID: 138, Code: "7390", group: 6, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: true},   // Supervivencia del injerto al año tras el trasplante hepático (%)
	{ID: 379, Code: "7480", group: 7, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Utilización de ácido acetilsalicílico en personas sin enfermedad cardiovascular
	{ID: 334, Code: "7320", group: 7, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Utilización de AINEs en personas con enfermedad cardiovascular
	{ID: 335, Code: "7340", group: 7, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Utilización de hipolipemiantes en personas de 75 y más años sin enfermedad cardiovascular
	{ID: 336, Code: "7420", group: 7, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Utilización de benzodiacepinas de vida media larga en personas de 65 y más años
	{ID: 369, Code: "4270", group: 7, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Porcentaje de pacientes polimedicados en personas de 75 y más años
	{ID: 123, Code: "7220", group: 7, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Tasa de notificación de sospechas de reacciones adversas graves a medicamentos
	{ID: 133, Code: "7330", group: 7, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Tasa de amputaciones miembro inferior en personas diabéticas (Hospitales SNS)
	{ID: 121, Code: "7200", group: 7, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Tasa de fracturas de cadera en pacientes ingresados (Hospitales SNS)
	{ID: 328, Code: "7090", group: 7, KeyIndicator: true, Sex: sexTotalOnly, NationalOnly: false},   // Porcentaje de trauma obstétrico en parto vaginal no instrumentado en el Sistema Nacional de Salud
	{ID: 329, Code: "7100", group: 7, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Porcentaje de trauma obstétrico en parto vaginal instrumentado en el Sistema Nacional de Salud
	{ID: 337, Code: "7430", group: 7, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Tasa de sepsis postquirúrgica en cirugía abdominopélvica en el Sistema Nacional de Salud
	{ID: 338, Code: "7450", group: 7, KeyIndicator: true, Sex: sexTotalOnly, NationalOnly: false},   // Prevalencia total de pacientes con IRAS (infecciones relacionadas con la asistencia sanitaria) en hospitales de agudos
	{ID: 339, Code: "7460", group: 7, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Porcentaje de Staphylococcus aureus resistente a la meticilina (SARM)
	{ID: 340, Code: "7470", group: 7, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Porcentaje de Escherichia coli resistente a cefalosporinas de 3ª generación (C3G)
	{ID: 368, Code: "4260", group: 7, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Porcentaje de uso de cefalosporinas de 3ª generación de uso sistémico con respecto al uso total de antibacterianos de uso sistémico
	{ID: 125, Code: "7240", group: 7, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Mortalidad intrahospitalaria global por cada 100 altas hospitalarias (SNS)
	{ID: 129, Code: "7280", group: 7, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Mortalidad intrahospitalaria postinfarto por cada 100 altas por infarto (SNS)
	{ID: 127, Code: "7260", group: 7, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Mortalidad intrahospitalaria tras angioplastia coronaria por cada 100 altas con dicho procedimiento (hospitales SNS)
	{ID: 128, Code: "7270", group: 7, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Mortalidad intrahospitalaria tras fractura de cadera por cada 100 altas por dicho diagnóstico (SNS)
	{ID: 132, Code: "7310", group: 7, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Mortalidad intrahospitalaria de pacientes con neumonía por cada 100 altas por neumonía (SNS)
	{ID: 134, Code: "7350", group: 8, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Grado de satisfacción de los ciudadanos con el funcionamiento del sistema sanitario público
	{ID: 346, Code: "8470", group: 8, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Valoración positiva de la coordinación entre los distintos profesionales del sistema sanitario público
	{ID: 341, Code: "8400", group: 8, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Satisfacción media de los ciudadanos con la información recibida en la consulta del médico de familia sobre su problema de salud
	{ID: 342, Code: "8410", group: 8, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Valoración positiva de la atención recibida en las consultas del médico de familia de la sanidad pública
	{ID: 344, Code: "8430", group: 8, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Participación en las decisiones sobre su problema de salud y su tratamiento en Atención Primaria
	{ID: 136, Code: "7370", group: 8, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Satisfacción media de los ciudadano con la información recibida en la consulta del médico especialista sobre su problema de salud
	{ID: 343, Code: "8420", group: 8, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Valoración positiva de la atención recibida en las consultas del médico especialista de la sanidad pública
	{ID: 345, Code: "8440", group: 8, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Participación en las decisiones sobre su problema de salud y su tratamiento en Atención Especializada
	{ID: 347, Code: "8450", group: 8, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Inaccesibilidad declarada a la atención dental por motivos económicos
	{ID: 348, Code: "8460", group: 8, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Inaccesibilidad declarada a los medicamentos recetados por motivos económicos (en los últimos 12 meses)
	{ID: 217, Code: "3030", group: 9, KeyIndicator: true, Sex: sexTotalOnly, NationalOnly: false},   // Cobertura (%) de personas mayores de 64 años vacunadas frente a la gripe
	{ID: 59, Code: "3110", group: 9, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},   // Cobertura (%) de vacunación frente a sarampión-rubéola-parotiditis (1ª dosis)
	{ID: 60, Code: "3120", group: 9, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},   // Cobertura (%) de vacunación frente a sarampión-rubéola-parotiditis (2ª dosis)
	{ID: 349, Code: "8500", group: 9, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Porcentaje de personas de 50 a 69 años con prueba de sangre oculta en heces realizada con la frecuencia recomendada (cada 2 años)
	{ID: 218, Code: "3140", group: 9, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Porcentaje de mujeres de 50 a 69 años con mamografía realizada con la frecuencia recomendada
	{ID: 350, Code: "8510", group: 9, KeyIndicator: false, Sex: sexWomenOnly, NationalOnly: false},  // Porcentaje de mujeres de 25 a 65 años con prueba de citología vaginal en los últimos 3 años
	{ID: 351, Code: "8520", group: 9, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Accesibilidad a atención primaria en 24-48 horas desde la solicitud de la cita
	{ID: 150, Code: "8100", group: 9, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Pacientes en espera para una primera consulta en Atención Especializada por 1000 hab.
	{ID: 169, Code: "8290", group: 9, KeyIndicator: true, Sex: sexTotalOnly, NationalOnly: false},   // Tiempo medio de espera para una primera consulta Atención Especializada
	{ID: 352, Code: "8530", group: 9, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Porcentaje de pacientes con más de 2 meses de espera para consulta en Atención Especializada
	{ID: 141, Code: "8010", group: 9, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Pacientes en espera para una intervención quirúgica no urgente por 1000 hab.
	{ID: 160, Code: "8200", group: 9, KeyIndicator: true, Sex: sexTotalOnly, NationalOnly: false},   // Tiempo medio de espera (días) para una intervención quirúgica no urgente
	{ID: 353, Code: "8540", group: 9, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Porcentaje de pacientes con más de 6 meses de espera para intervenciones quirúrgicas no urgentes
	{ID: 354, Code: "8550", group: 9, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Tiempo medio de espera (días) de los pacientes en espera estructural para colecistectomía
	{ID: 355, Code: "8560", group: 9, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Tiempo medio de espera (días) de los pacientes en espera estructural para histerectomía
	{ID: 356, Code: "8570", group: 9, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Tiempo medio de espera (días) de los pacientes en espera estructural para prótesis de rodilla
	{ID: 65, Code: "4060", group: 10, KeyIndicator: true, Sex: sexTotalOnly, NationalOnly: false},   // Personal médico atención primaria por 1000 personas asignadas
	{ID: 67, Code: "4080", group: 10, KeyIndicator: true, Sex: sexTotalOnly, NationalOnly: false},   // Personal de enfermería en atención primaria por 1000 personas asignadas
	{ID: 71, Code: "5000", group: 10, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Frecuentación en medicina de atención primaria por persona asignada/año
	{ID: 73, Code: "5030", group: 10, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},      // Frecuentación en enfermería de atención primaria por persona asignada/año
	{ID: 64, Code: "4050", group: 10, KeyIndicator: true, Sex: sexTotalOnly, NationalOnly: false},   // Personal médico en atención especializada por 1000 hab.
	{ID: 283, Code: "4059", group: 10, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false}, // Personal médico en atención especializada por 1000 hab. (% SNS)
	{ID: 66, Code: "4070", group: 10, KeyIndicator: true, Sex: sexTotalOnly, NationalOnly: false},   // Personal de enfermería en atención especializada por 1000 hab.
	{ID: 284, Code: "4079", group: 10, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false}, // Personal de enfermería en atención especializada por 1000 hab. (% SNS)
	{ID: 74, Code: "5040", group: 10, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Frecuentación en consultas de atención especializada por 1000 hab./año
	{ID: 285, Code: "5049", group: 10, KeyIndicator: true, Sex: sexTotalOnly, NationalOnly: false},  // Frecuentación en consultas de atención especializada (% SNS)
	{ID: 69, Code: "4100", group: 10, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Puestos en hospitales de día por 1000 hab.
	{ID: 295, Code: "4109", group: 10, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false}, // Puestos en hospitales de día por 1000 hab. (% SNS)
	{ID: 76, Code: "5060", group: 10, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Frecuentación en hospitales de día por 1000 hab./año
	{ID: 287, Code: "5069", group: 10, KeyIndicator: true, Sex: sexTotalOnly, NationalOnly: false},  // Frecuentación registrada en hospitales de día (% SNS)
	{ID: 68, Code: "4090", group: 10, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Camas hospitalarias en funcionamiento por 1000 hab.
	{ID: 294, Code: "4099", group: 10, KeyIndicator: true, Sex: sexTotalOnly, NationalOnly: false},  // Camas hospitalarias en funcionamiento (% SNS)
	{ID: 75, Code: "5050", group: 10, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Frecuentación de ingresos hospitalarios por 1000 hab./año
	{ID: 286, Code: "5059", group: 10, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false}, // Frecuentación de hospitalizacion (% SNS)
	{ID: 361, Code: "4200", group: 10, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false}, // Estancia media en hospitales agudos en el Sistema Nacional de Salud
	{ID: 362, Code: "4210", group: 10, KeyIndicator: true, Sex: sexTotalOnly, NationalOnly: false},  // Frecuentación en urgencias de atención primaria
	{ID: 363, Code: "4220", group: 10, KeyIndicator: true, Sex: sexTotalOnly, NationalOnly: false},  // Frecuentación de urgencias hospitalarias
	{ID: 364, Code: "4230", group: 10, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false}, // Demandas asistenciales de los Servicios de urgencias y emergencias 112/061
	{ID: 220, Code: "4120", group: 10, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false}, // Equipos de tomografía axial computarizada (TAC) en funcionamiento por 100 000 hab.
	{ID: 297, Code: "4129", group: 10, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false}, // Equipos de tomografía axial computarizada (TAC) en funcionamiento (% SNS)
	{ID: 221, Code: "4130", group: 10, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false}, // Equipos de resonancia magnética nuclear (RMN) por 100 000 hab.
	{ID: 298, Code: "4139", group: 10, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false}, // Equipos de resonancia magnética nuclear (RMN) (% SNS)
	{ID: 91, Code: "5760", group: 10, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},       // Porcentaje de cirugía ambulatoria en el SNS (Hospitales SNS)
	{ID: 77, Code: "5100", group: 10, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false},  // Tasa de intervenciones quirúrgicas por 1000 hab./año
	{ID: 288, Code: "5109", group: 10, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false}, // Tasa de intervenciones quirúrgicas (% SNS)
	{ID: 365, Code: "4240", group: 10, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},     // Tasa de angioplastia coronaria por 10 000 hab. en el Sistema Nacional de Salud
	{ID: 366, Code: "4250", group: 10, KeyIndicator: false, Sex: sexSplit, NationalOnly: false},     // Tasa de cirugía de sustitución de rodilla (prótesis) por 10 000 hab. en el Sistema Nacional de Salud
	{ID: 367, Code: "4290", group: 10, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false}, // Consumo de medicamentos genéricos en oficinas de farmacia| (% de envases sobre el total de medicamentos)
	{ID: 104, Code: "5930", group: 10, KeyIndicator: true, Sex: sexTotalOnly, NationalOnly: false},  // DHD antidepresivos
	{ID: 103, Code: "5920", group: 10, KeyIndicator: true, Sex: sexTotalOnly, NationalOnly: false},  // DHD sustancias hipnóticas y sedantes
	{ID: 102, Code: "5910", group: 10, KeyIndicator: true, Sex: sexTotalOnly, NationalOnly: false},  // DHD de antibióticos
	{ID: 370, Code: "4280", group: 10, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false}, // Tasa anual de procedimientos de trasplante por Comunidad Autónoma de residencia por millón de habitantes
	{ID: 105, Code: "6010", group: 11, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: true},  // Gasto sanitario (total) por habitante
	{ID: 106, Code: "6020", group: 11, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: true},  // Gasto sanitario público por habitante
	{ID: 107, Code: "6030", group: 11, KeyIndicator: true, Sex: sexTotalOnly, NationalOnly: false},  // Gasto sanitario público gestionado por las comunidades autónomas, por habitante protegido
	{ID: 357, Code: "6120", group: 11, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false}, // Porcentaje de variación interanual del gasto farmacéutico a través de recetas médicas SNS en oficinas de farmacia
	{ID: 108, Code: "6040", group: 11, KeyIndicator: true, Sex: sexTotalOnly, NationalOnly: false},  // Porcentaje del gasto sanitario en atención primaria
	{ID: 109, Code: "6050", group: 11, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false}, // Porcentaje del gasto de los servicios de atención especializada
	{ID: 113, Code: "6090", group: 11, KeyIndicator: true, Sex: sexTotalOnly, NationalOnly: false},  // Porcentaje del gasto dedicado a conciertos
	{ID: 110, Code: "6060", group: 11, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false}, // Porcentaje del gasto en farmacia
	{ID: 358, Code: "6130", group: 11, KeyIndicator: true, Sex: sexTotalOnly, NationalOnly: false},  // Gasto farmacéutico por habitante y año a través de recetas médicas SNS en oficinas de farmacia
	{ID: 359, Code: "6110", group: 11, KeyIndicator: true, Sex: sexSplit, NationalOnly: false},      // Gasto medio anual de consumo por persona en bienes y servicios sanitarios (euros)
	{ID: 111, Code: "6070", group: 11, KeyIndicator: true, Sex: sexTotalOnly, NationalOnly: false},  // Porcentaje del gasto en remuneración de personal
	{ID: 224, Code: "6100", group: 11, KeyIndicator: false, Sex: sexTotalOnly, NationalOnly: false}, // Porcentaje de gasto sanitario público en remuneración del personal destinado a formación de residentes
}

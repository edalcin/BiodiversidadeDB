---
type: Glossary
title: "Glossário da limpeza pós-ingestão"
description: "Termos da limpeza e qualificação das ocorrências, e os sinônimos a evitar."
---

# Limpeza e qualificação das ocorrências

Processo posterior à ingestão, que testa, corrige e classifica as ocorrências já harmonizadas. Os termos gerais do projeto estão no [glossário principal](../CONTEXT.md).

## Language

**Base RAW**:
A base gerada pela ingestão, já harmonizada e nunca alterada pela limpeza.
_Avoid_: "dados brutos", porque a Harmonização já aconteceu.

**Rotina de limpeza**:
Cada um dos três processos independentes, Taxonomy, Space e Time, que testam e corrigem uma dimensão das ocorrências da Base RAW.
_Avoid_: "etapa", porque não há ordem entre elas.

**Base da rotina**:
A base gerada por uma Rotina de limpeza, com todas as ocorrências, mas só os campos da sua dimensão. Pode ser apagada depois da Consolidação.
_Avoid_: "base final", que é a Base limpa ou a de rejeitados.

**Consolidação**:
O processo que junta os resultados das três Rotinas de limpeza, aplica os testes que cruzam dimensões e separa a Base limpa da Base de rejeitados.
_Avoid_: "quarta rotina".

**Correção**:
Troca de um valor errado ou suspeito pela única alternativa possível, confirmada por evidência independente. Depende dos outros dados do registro.
_Avoid_: usar para Padronização ou Preenchimento.

**Preenchimento**:
Inclusão de um valor em um campo vazio, quando outros campos do mesmo registro o determinam sem estimativa.
_Avoid_: "imputação", que admite estimativa.

**Padronização**:
Troca em que o mesmo valor original sempre vira o mesmo valor novo, em qualquer registro, como `Animallia` para `Animalia`.
_Avoid_: "Harmonização", que acontece na ingestão.

**Lista de equivalências**:
Relação de grafias e do valor oficial de cada uma, revisada pelo responsável. Só as linhas aprovadas são usadas na Padronização.
_Avoid_: "dicionário", "de-para".

**Dado de referência**:
Lista de nomes ou dado geográfico de terceiros com que as Rotinas de limpeza comparam as ocorrências. Não inclui os Catálogos nacionais, que já estão na Base RAW, nem as Listas de equivalências, que são do projeto.
_Avoid_: "referência" isolado, que também pode ser a fonte citada por uma regra.

**Manifesto**:
Relação dos Dados de referência, com a versão que as rotinas devem usar, a origem, a licença e o crédito de cada um.
_Avoid_: "lista", que é a Lista de equivalências.

**Sugestão**:
Valor alternativo que a rotina encontrou, mas não aplicou por falta de confirmação.

**Marca**:
Aviso sobre uma ocorrência que não a rejeita: algo que falta ou que merece atenção.
_Avoid_: "erro", e usar para Motivo de rejeição.

**Motivo de rejeição**:
Problema que leva a ocorrência à Base de rejeitados. Um só basta.
_Avoid_: "marca", que não rejeita.

**Catálogos nacionais**:
A Flora e Funga do Brasil e o Catálogo Taxonômico da Fauna do Brasil, única autoridade para o Nome aceito ou válido.
_Avoid_: "referência" isolado, que também pode ser o Catalogue of Life.

**Nome aceito ou válido**:
Nome que um Catálogo nacional adota para o táxon, em vez dos sinônimos: "nome aceito" em plantas, algas e fungos, "nome válido" em animais. Nos dados, os dois têm `taxonomicStatus` = `accepted`.
_Avoid_: "nome aceito" para animais; "nome válido" para plantas, algas e fungos, em que lembra a publicação válida; e "espécie válida", porque o nome é que é válido.

**Nome fora do catálogo nacional**:
Nome que os Catálogos nacionais não têm, mas é Nome reconhecido. Não é erro.
_Avoid_: "nome inválido".

**Nome reconhecido**:
Nome que existe no Catalogue of Life, em qualquer situação, com a mesma grafia ou com uma Variante de grafia. Não diz que a identificação está certa.
_Avoid_: "Nome aceito ou válido", que é um julgamento taxonômico.

**Variante de grafia**:
Forma do mesmo nome que só difere na terminação de gênero gramatical ou em uma diferença prevista nos códigos de nomenclatura, como `hayi` e `hayii`.
_Avoid_: "erro de grafia", que é qualquer outra diferença; e "sinônimo", que é outro nome.

**Epíteto solto**:
Nome publicado só com o epíteto, da espécie ou da subespécie, e o gênero em outro campo.

**Identificação incerta**:
Identificação que o taxonomista qualificou com `cf.`, `aff.`, `gr.` ou `?`. Vale só até gênero e não é erro.

**Evidência**:
Coleta da Base limpa, ligada à espécie, que comprova um atributo declarado por um Catálogo nacional. Uma basta.
_Avoid_: "prova da identificação", porque ela não diz que o nome está certo.

**Indício**:
Registro ou testemunho citado que sugere um atributo declarado, mas não o comprova: identificação incerta, nome ambíguo, espécie vinda só da Identificação da coleta, Registro rejeitado, material cultivado de espécie que não é exótica ou testemunho citado sem ocorrência na UF.
_Avoid_: "evidência", que comprova; e usar para a Ocorrência fora do declarado.

**Atributo verificável**:
Atributo declarado por um Catálogo nacional que as ocorrências podem comprovar: a UF, o bioma e a presença no Brasil. Só ele gera Inconsistência.

**Atributo verificável em parte**:
Atributo declarado sobre o qual um achado é útil, mas a falta dele não diz nada, como a forma de vida e o endemismo.
_Avoid_: "não conferido", que é o atributo não verificável ou sem palavra de busca aprovada.

**Inconsistência**:
Declaração de um Atributo verificável sem nenhuma Evidência.
_Avoid_: "erro do catálogo", porque a falta de registro não prova ausência.

**Ocorrência fora do declarado**:
Coleta que valeria como Evidência, em uma UF ou um bioma que o Catálogo nacional não declara para a espécie. Não diz se falta algo no catálogo.
_Avoid_: "indício", que sugere algo declarado; e "lacuna do catálogo", que afirma a causa.

**Distribuição não declarada**:
Situação da espécie com Nome aceito ou válido para a qual o Catálogo nacional não informa nenhuma UF ou nenhum bioma.
_Avoid_: "Ocorrência fora do declarado", que exige alguma declaração para comparar.

**Fórmula de híbrido**:
Identificação que cita as duas espécies cruzadas, como `Rhinella crucifer x ornata`. Não é nome de espécie nem erro.
_Avoid_: "híbrido" isolado, que também pode ter nome próprio, como `Citrus ×limon`.

**Ponto confiável**:
Coordenada precisa o bastante, e longe o bastante do limite, para determinar a UF ou o município.
_Avoid_: "ponto válido", que só diz que a coordenada passou nos testes.

**Ponto de referência**:
Coordenada de uma sede municipal ou de um centroide, usada no lugar do local real da coleta.
_Avoid_: "coordenada errada".

**Data parcial**:
Data que traz só o que a fonte informou, o ano ou o ano e o mês. Não é erro.
_Avoid_: "data incompleta", que sugere que se deva completá-la.

**Rebaixamento**:
Retirada da parte duvidosa de uma data, que passa a ser uma Data parcial.
_Avoid_: "Correção", porque nenhum valor novo é proposto.

**Data típica de campo vazio**:
Data que um programa grava no lugar de um campo sem valor, como a data zero das planilhas. Equivale a não ter data.
_Avoid_: "data errada".

**Período de coleta**:
Intervalo entre duas datas em que a coleta aconteceu. Não é divergência entre datas.

**Coleta numerada**:
Ato de coleta identificado pelo coletor principal, pelo número que ele atribuiu e pela data, como `Forzza 2843`. Pode reunir várias Duplicatas de herbário.
_Avoid_: "ocorrência", que no Darwin Core se refere ao organismo.

**Identificador da coleta**:
Texto, no campo `gatheringID`, com o sobrenome do coletor principal, o número e a data de consenso, comum a todas as amostras de uma Coleta numerada. Vale só na versão da base em que foi gerado.
_Avoid_: `eventID`, que identifica um evento que pode reunir vários números; e "identificador do indivíduo".

**Data de consenso**:
Data que mais herbários publicam para a mesma Coleta numerada. No empate, só a parte que as datas têm em comum.
_Avoid_: "data correta", porque mede concordância, não verdade.

**Duplicata de herbário**:
Cada uma das amostras de uma mesma Coleta numerada, guardadas em um ou mais herbários, cada uma com o seu registro. É um espécime legítimo.
_Avoid_: "registro duplicado", que é a mesma amostra publicada mais de uma vez.

**Cópia da mesma exsicata**:
Registro da mesma amostra física publicado em outro conjunto de dados. Conta como uma só amostra.
_Avoid_: "duplicata", que é outra amostra da mesma coleta.

**Cópia da mesma amostra**:
Registro da mesma amostra física, de herbário ou de coleção zoológica, publicado em outro conjunto de dados. A Cópia da mesma exsicata é o caso do herbário.
_Avoid_: "redundante", que costuma ser outro espécime.

**Registro redundante**:
Registro com o mesmo nome, a mesma coordenada em 3 casas e a mesma data de outro. Costuma ser um espécime distinto e não é erro.
_Avoid_: "duplicado" e "duplicata".

**Registro principal**:
O registro mais completo de um grupo de cópias ou de redundantes, usado quando se quer um só por grupo.
_Avoid_: "registro correto" ou "original".

**Ponto discrepante**:
Coordenada muito mais distante dos outros pontos da mesma espécie do que o normal. É um alerta, não um erro.
_Avoid_: "coordenada errada".

**Homônimo**:
Coletor diferente com o mesmo sobrenome. Pode ter usado o mesmo número em outra Coleta numerada.

**Coletor não confiável**:
Nome publicado como coletor que não identifica quem coletou, como o de uma instituição ou um nome repetido em todo o conjunto. Conta como ausente no reconhecimento das coletas.
_Avoid_: "coletor errado".

**Nível de confiança**:
Grau de segurança, alto, médio ou baixo, de que um registro pertence à sua Coleta numerada.

**Propagação**:
Uso do valor de uma Duplicata de herbário para completar ou corrigir outra amostra da mesma Coleta numerada.
_Avoid_: "Preenchimento", que usa só dados do próprio registro.

**Fonte**:
Amostra que fornece o valor em uma Propagação. Tem Nível de confiança alto ou médio, e o valor passou nos testes.
_Avoid_: usar para o conjunto de dados de origem.

**Data isolada**:
Data válida, publicada por um só herbário, que contraria a data em que dois ou mais concordam para a mesma Coleta numerada. Não serve de Fonte.
_Avoid_: "data errada", porque ela passa nos testes.

**Identificação da coleta**:
Espécie em que as Fontes de uma Coleta numerada concordam, atribuída em campo próprio a uma amostra sem espécie.
_Avoid_: "nome corrigido", porque o nome publicado não muda.

**Rodada**:
Uma execução completa de uma Rotina de limpeza ou da Consolidação. Os seus números ficam guardados para comparação.
_Avoid_: "carga", que é a ingestão da Base RAW.

**Caso de teste**:
Registro com o resultado esperado de uma regra, conferido automaticamente a cada mudança no código.
_Avoid_: "caso" isolado, que também pode ser o Caso de curadoria.

**Amostra conferida**:
Registros reais atingidos por uma regra, que o responsável avalia como certos ou errados para aprovar a regra.
_Avoid_: "amostra" isolado, que também é a amostra de herbário; e "validação por especialista".

**Faixa esperada**:
Variação aceitável do número de registros que uma regra altera ou reprova em uma Rodada. Fora dela, a Rodada para antes de substituir a base.
_Avoid_: "limiar", que é o valor usado dentro de uma regra.

**Relatório de rodada**:
Relatório público que cada Rodada gera automaticamente, com o que cada regra fez e os problemas de cada conjunto de dados. Não é verificado por especialista.
_Avoid_: "relatório final".

**Registro reprovado**:
Registro com um valor que não passou em uma regra. Só vira Registro rejeitado se a Consolidação não corrigir o valor.
_Avoid_: usar como sinônimo de Registro rejeitado.

**Relatório para o curador**:
Relatório opcional, um por conjunto de dados de herbário ou coleção zoológica brasileira, com o que deveria ser corrigido ou acrescentado na fonte. Reúne Itens para o curador.
_Avoid_: "Relatório de rodada", que descreve o processamento inteiro.

**Item para o curador**:
Um campo de um registro que a coleção deveria corrigir, acrescentar ou conferir. "Conferir" é uma dúvida em que a coleção pode ter razão.
_Avoid_: "erro", porque só parte dos itens é erro; e "Caso de curadoria", que reúne registros rejeitados de vários conjuntos.

**Relatório para o catálogo**:
Relatório opcional, um para a Flora e Funga e outro para o Catálogo da Fauna, que compara os nomes com o Catalogue of Life. Destina-se às equipes que mantêm os Catálogos nacionais.
_Avoid_: "Relatório para o curador", que é de uma coleção.

**Divergência com o Catalogue of Life**:
Diferença entre um Catálogo nacional e o Catalogue of Life na presença, na grafia ou na situação de um nome. Não indica qual dos dois está certo.
_Avoid_: "erro do catálogo".

**Registro incompleto**:
Ocorrência em que falta informação, como coordenada ou data, sem que haja erro. Fica na Base limpa, com marcação do que falta.
_Avoid_: "registro inválido".

**Nível de qualidade**:
Grau, de 1 a 3, de quanta informação útil um registro da Base limpa tem no nome, no local e na data. O nível geral é o pior dos três. Não mede se o registro está certo.
_Avoid_: "Nível de confiança", que é da Coleta numerada; e "nota".

**Registro rejeitado**:
Ocorrência com um valor presente errado ou suspeito que não foi corrigido, ou Registro fora de escopo. Vai para a Base de rejeitados.
_Avoid_: "registro excluído": nada é apagado.

**Registro fora de escopo**:
Ocorrência que não documenta a presença de um organismo atual no Brasil: fóssil, registro de ausência ou coleta feita em outro país. É rejeitada mesmo sem erro.
_Avoid_: "registro inválido".

**Curadoria dos rejeitados**:
Revisão da Base de rejeitados por especialistas, um Caso de curadoria por vez.
_Avoid_: confundir com o trabalho do curador do herbário, que corrige os dados na fonte.

**Caso de curadoria**:
Conjunto dos registros rejeitados pelo mesmo Motivo de rejeição e com o mesmo valor, de qualquer conjunto de dados. É a unidade que o especialista avalia.
_Avoid_: "registro", porque um caso pode reunir milhares.

**Registro recuperável**:
Registro rejeitado que pertence a um só Caso de curadoria. Resolver o caso basta para levá-lo à Base limpa.

**Base limpa**:
A base final com todas as ocorrências que não foram rejeitadas, inclusive as incompletas.

**Base de rejeitados**:
A base final com os Registros rejeitados e os motivos de cada rejeição.

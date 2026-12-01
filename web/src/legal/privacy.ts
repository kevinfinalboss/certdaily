import { legal } from "./meta";

const { controller, privacyEmail: email, site } = legal;

const ptBR = `
Esta Política explica quais dados pessoais o CertDaily trata, por que, por quanto tempo, com quem eles são compartilhados e como você exerce seus direitos. Ela segue a Lei Geral de Proteção de Dados (Lei nº 13.709/2018, "LGPD") e o Marco Civil da Internet (Lei nº 12.965/2014).

Em resumo:

- Coletamos o mínimo para o serviço funcionar: seu e-mail, um nome para o ranking e o seu progresso nos estudos.
- Não vendemos dados, não exibimos publicidade e não usamos cookies de rastreamento de terceiros.
- Você pode baixar, corrigir ou excluir seus dados e escolher quais e-mails recebe.

## 1. Quem é o responsável pelos seus dados

O CertDaily (${site}) é mantido por **${controller}**, pessoa física, que é o **controlador** dos seus dados pessoais. Ou seja, é quem decide como e por que eles são tratados.

Como agente de tratamento de pequeno porte, o CertDaily não indica um encarregado pelo tratamento de dados pessoais (DPO), como permite a Resolução CD/ANPD nº 2/2022. Em vez disso, mantém um **canal de privacidade**: para qualquer assunto sobre seus dados e para exercer seus direitos, escreva para **${email}**.

## 2. Quais dados tratamos

### 2.1 Dados que você nos informa

- **E-mail**, quando você entra com um link de acesso.
- **Nome exibido no ranking**, que você escolhe e pode mudar a qualquer momento no seu perfil.
- **Mensagens** que você nos envia por e-mail.

### 2.2 Dados recebidos quando você entra com GitHub ou Google

Se você escolher entrar com GitHub ou Google, recebemos do provedor:

- o identificador da sua conta nele;
- o seu e-mail verificado;
- o seu nome;
- a sua foto de perfil.

Pedimos apenas esses dados básicos. **Não temos acesso** à sua senha, aos seus repositórios, aos seus contatos, aos seus arquivos ou a qualquer outro dado da sua conta no provedor.

### 2.3 Dados do seu uso do CertDaily

- **Progresso**:
  - lições iniciadas e concluídas;
  - se cada resposta de exercício estava certa ou errada (não guardamos o texto do que você digitou);
  - XP, sequência de dias (uptime) e recorde;
  - questões agendadas para revisão e plantões feitos;
  - conceitos do manual que você leu;
  - labs concluídos.
- **Preferências**: idioma do site e quais e-mails opcionais você quer receber.
- **E-mails enviados a você**: conteúdo, data e situação do envio.
- **Sessão**: um token aleatório que mantém você conectado. Guardamos apenas uma versão cifrada (hash) dele.

### 2.4 Labs práticos

Cada lab cria um ambiente temporário e isolado só para você, onde os comandos que você digita são executados.

- **Não gravamos** o histórico do terminal.
- O ambiente, e tudo o que você criou nele, **é apagado** quando o tempo do lab acaba ou quando você o encerra.
- Guardamos apenas o resultado: qual lab, quando e se você passou.

Não coloque dados pessoais, senhas ou segredos reais dentro de um lab. Alguns labs têm uma página de visualização acessível por um endereço próprio enquanto o lab está ativo.

### 2.5 Dados técnicos

- **Endereço IP**: usamos o seu IP, apenas em memória, para limitar tentativas excessivas e evitar abusos. Ele não é gravado no nosso banco de dados.
- **Registros técnicos (logs)**: os servidores registram, por pouco tempo, a rota acessada, o resultado e a duração de cada requisição. Eventos de login também registram o seu identificador interno. Usamos esses registros para manter o serviço funcionando e investigar falhas e abusos.
- **Rede de entrega**: o fornecedor que entrega e protege o site trata o seu IP e dados da conexão (como navegador e país) para esse fim.

### 2.6 Pagamentos

Quando os planos pagos estiverem disponíveis, os pagamentos serão processados por um provedor de pagamentos especializado.

- **Não recebemos nem armazenamos** dados completos de cartão.
- **Guardamos o registro da contratação:** plano, valores, datas, situação do pagamento e os identificadores da transação.
- **Dados fiscais** exigidos por lei, como nome e CPF de quem paga, quando a emissão de documento fiscal exigir.

## 3. Para que usamos os dados e com qual base legal

| Finalidade | Dados | Base legal (LGPD) |
|---|---|---|
| Criar e manter sua conta, autenticar você e salvar seu progresso | e-mail, dados do provedor, progresso, sessão | Execução de contrato (art. 7º, V) |
| Oferecer as lições, revisões, labs e o ranking | progresso, nome no ranking | Execução de contrato (art. 7º, V) |
| Enviar o link de acesso e o e-mail de boas-vindas | e-mail, nome, idioma | Execução de contrato (art. 7º, V) |
| Enviar lembretes da sua sequência, alertas de revisão e o relatório semanal, que você pode desligar | e-mail, nome, progresso, idioma | Legítimo interesse (art. 7º, IX), com opção de recusa a qualquer momento |
| Proteger o serviço contra abusos, fraudes e ataques | IP, logs, sessão | Legítimo interesse (art. 7º, IX) |
| Processar pagamentos e cumprir obrigações fiscais | dados da contratação e fiscais | Execução de contrato (art. 7º, V) e cumprimento de obrigação legal (art. 7º, II) |
| Responder a solicitações, cumprir a lei e defender direitos | dados necessários a cada caso | Obrigação legal (art. 7º, II) e exercício regular de direitos (art. 7º, VI) |
| Melhorar o conteúdo e o produto | progresso, de forma agregada | Legítimo interesse (art. 7º, IX) |

Não usamos seus dados para publicidade, não traçamos perfis para fins de marketing de terceiros e não tomamos decisões automatizadas que produzam efeitos jurídicos sobre você. XP, sequência, revisões e posição no ranking são calculados automaticamente a partir do seu uso.

## 4. Modo visitante

Você pode experimentar lições sem criar conta. Nesse caso, criamos um perfil de visitante anônimo, sem e-mail, ligado a um cookie de sessão do seu navegador, para guardar o seu progresso.

- **Ao criar uma conta:** o progresso do visitante passa para ela.
- **Restrições:** visitantes não aparecem no ranking e não podem usar labs.
- **Inatividade:** perfis de visitante sem atividade por 12 meses podem ser excluídos.

## 5. O que outras pessoas veem

Usuários conectados veem, no **ranking semanal**, o seu **nome no ranking** e o XP que você ganhou na semana. O seu e-mail nunca é exibido a outros usuários.

## 6. Cookies e armazenamento no navegador

Usamos apenas o necessário para o site funcionar:

| Nome | Para que serve | Duração |
|---|---|---|
| \`__Host-cd_session\` (ou \`cd_session\`) | Mantém você conectado. Essencial. | 30 dias |
| \`__Host-cd_oauth\` (ou \`cd_oauth\`) | Protege o login com GitHub ou Google contra fraudes. Essencial. | 10 minutos |
| \`NEXT_LOCALE\` | Lembra o idioma que você escolheu. | 1 ano |
| Armazenamento local (\`localStorage\`) | Lembra a trilha que você está estudando. | Até você limpar os dados do navegador |
| Cookies de segurança da rede de entrega | Proteção contra bots e abusos, definidos pelo fornecedor da rede. | Curta duração |

Não usamos cookies de publicidade nem de análise de terceiros. Se você bloquear os cookies essenciais, não conseguirá ficar conectado.

## 7. Com quem compartilhamos

Não vendemos nem alugamos dados pessoais. Compartilhamos apenas com fornecedores que nos ajudam a operar o serviço (os **operadores**), na medida do necessário e sob obrigação de proteção. São estas as categorias:

| Categoria | O que faz | Onde |
|---|---|---|
| Rede de entrega e DNS | Entrega o site, resolve o domínio e o protege contra ataques | Estados Unidos e rede global |
| Envio de e-mail | Envia os e-mails da plataforma | Estados Unidos |
| Hospedagem | Servidores onde o CertDaily e o banco de dados rodam | Brasil ou exterior |
| Pagamentos | Processa as cobranças, quando os planos pagos existirem | Conforme o provedor |

Se você quiser saber quais empresas estão em uso em cada categoria, peça pelo canal de privacidade e informaremos, como garante o art. 18, VII, da LGPD.

**GitHub e Google** só participam se você escolher entrar com eles. Nesse caso, a troca de dados com eles também segue as políticas de privacidade de cada um.

Também podemos compartilhar dados quando a lei exigir, por ordem de autoridade competente, ou para proteger direitos do CertDaily, de usuários ou de terceiros.

## 8. Transferência internacional

Alguns fornecedores estão fora do Brasil, principalmente nos Estados Unidos. Essas transferências seguem o art. 33 da LGPD: são feitas para cumprir o contrato com você e com garantias contratuais de proteção dos dados oferecidas por esses fornecedores.

## 9. Por quanto tempo guardamos

| Dado | Prazo |
|---|---|
| Conta e progresso | Enquanto a conta existir. Depois de um pedido de exclusão, apagamos em até 30 dias. |
| Sessões | 30 dias, ou até você sair. |
| Links de acesso por e-mail | Valem por 15 minutos e uma única vez. O registro é apagado até 1 dia após expirar. |
| E-mails enviados | 90 dias. |
| Ambientes de lab | Apagados ao fim do lab. |
| Logs técnicos | Por pouco tempo, em geral até 30 dias. |
| Perfis de visitante | Podem ser excluídos após 12 meses sem atividade. |
| Registros de pagamento e fiscais | Pelo prazo exigido pela legislação fiscal (em geral, 5 anos). |

Podemos manter dados por mais tempo quando a lei exigir ou para o exercício regular de direitos em processos.

## 10. Segurança

Adotamos medidas técnicas e administrativas para proteger seus dados:

- conexão cifrada (HTTPS);
- tokens de sessão e de acesso guardados apenas como hash;
- cookies protegidos (\`HttpOnly\`, \`Secure\` e \`SameSite\`);
- bloqueio de requisições vindas de outros sites;
- isolamento de cada lab em um ambiente próprio, sem acesso à internet nem a outros ambientes;
- acesso restrito aos servidores.

Nenhum sistema é totalmente seguro. Se ocorrer um incidente de segurança que possa trazer risco ou dano relevante a você, comunicaremos a você e à Autoridade Nacional de Proteção de Dados (ANPD), como prevê o art. 48 da LGPD.

## 11. Seus direitos

Pelo art. 18 da LGPD, você pode, a qualquer momento:

1. Confirmar se tratamos dados seus.
2. Acessar os seus dados.
3. Corrigir dados incompletos, inexatos ou desatualizados. O nome no ranking você mesmo muda no perfil.
4. Pedir a anonimização, o bloqueio ou a eliminação de dados desnecessários, excessivos ou tratados em desconformidade com a LGPD.
5. Receber os seus dados em formato estruturado (portabilidade).
6. Pedir a eliminação dos seus dados e da sua conta.
7. Saber com quem compartilhamos os seus dados.
8. Saber que pode não dar consentimento, e as consequências disso, quando o consentimento for a base legal.
9. Revogar o consentimento, quando for o caso.
10. Opor-se a tratamentos feitos com base no legítimo interesse, como os lembretes por e-mail.
11. Pedir a revisão de decisões tomadas unicamente com base em tratamento automatizado.

Para exercer qualquer desses direitos, escreva para **${email}** a partir do e-mail da sua conta. Podemos pedir uma confirmação de identidade para proteger você. Respondemos em até 15 dias.

Você também pode apresentar reclamação à ANPD (gov.br/anpd).

## 12. Crianças e adolescentes

O CertDaily é destinado a pessoas a partir de **13 anos**.

- **De 13 a 17 anos:** o uso depende da autorização e do acompanhamento dos pais ou do responsável legal, que também são responsáveis por qualquer contratação de plano pago.
- **Abaixo de 13 anos:** o CertDaily não deve ser usado. Se soubermos que um usuário tem menos de 13 anos, excluiremos a conta e os dados.

Tratamos dados de adolescentes sempre no seu melhor interesse, como determina o art. 14 da LGPD:

- coletamos apenas o necessário para o serviço;
- não exibimos publicidade;
- não compartilhamos esses dados para fins comerciais.

Os pais ou o responsável podem, a qualquer momento, pedir acesso, correção ou exclusão dos dados do adolescente pelo e-mail **${email}**.

## 13. E-mails que você recebe

- **Sempre enviados:** o link de acesso e o e-mail de boas-vindas, porque fazem parte do funcionamento da conta.
- **Opcionais:** os lembretes de sequência (uptime em risco e uptime caiu), os alertas de plantão e o relatório semanal.
  - Vêm ligados por padrão.
  - Você desliga cada um no seu perfil, pelo link "Descadastrar" no rodapé do e-mail, ou pelo botão de cancelar inscrição do seu aplicativo de e-mail.
  - Enviamos no máximo um desses e-mails por dia.

## 14. Mudanças nesta Política

Podemos atualizar esta Política para refletir mudanças no serviço ou na lei. Mudanças relevantes serão avisadas por e-mail ou no site com antecedência razoável. A data da versão em vigor fica no topo desta página.

## 15. Contato

${controller} · ${email}
`;

const en = `
This Policy explains which personal data CertDaily processes, why, for how long, who it is shared with and how you exercise your rights. It follows Brazil's General Data Protection Law (Law 13,709/2018, "LGPD") and the Brazilian Internet Civil Framework (Law 12,965/2014).

In short:

- We collect the minimum the service needs: your email, a name for the leaderboard and your study progress.
- We do not sell data, show ads or use third-party tracking cookies.
- You can download, correct or delete your data and choose which emails you get.

## 1. Who is responsible for your data

CertDaily (${site}) is run by **${controller}**, an individual, who is the **controller** of your personal data: the person who decides how and why it is processed.

As a small processing agent, CertDaily does not appoint a data protection officer (DPO), as ANPD Resolution 2/2022 allows. Instead it keeps a **privacy channel**: for anything about your data and to exercise your rights, write to **${email}**.

## 2. What data we process

### 2.1 Data you give us

- **Email**, when you sign in with a link.
- **Name shown on the leaderboard**, which you choose and can change anytime in your profile.
- **Messages** you send us by email.

### 2.2 Data we receive when you sign in with GitHub or Google

If you choose to sign in with GitHub or Google, the provider sends us:

- your account identifier there;
- your verified email;
- your name;
- your profile picture.

We only ask for this basic data. **We have no access** to your password, repositories, contacts, files or anything else in your account there.

### 2.3 Data about how you use CertDaily

- **Progress**:
  - lessons started and completed;
  - whether each exercise answer was right or wrong (we do not keep the text you typed);
  - XP, day streak (uptime) and record;
  - questions scheduled for review and on-call shifts taken;
  - manual concepts you read;
  - labs completed.
- **Preferences**: site language and which optional emails you want.
- **Emails sent to you**: content, date and delivery status.
- **Session**: a random token that keeps you signed in. We only store a hashed version of it.

### 2.4 Hands-on labs

Each lab creates a temporary, isolated environment just for you, where the commands you type run.

- **We do not record** your terminal history.
- The environment, and everything you created in it, **is deleted** when the lab time ends or you end it.
- We only keep the outcome: which lab, when and whether you passed.

Do not put personal data, passwords or real secrets in a lab. Some labs have a preview page reachable at its own address while the lab is running.

### 2.5 Technical data

- **IP address**: we use your IP, in memory only, to limit excessive attempts and prevent abuse. It is not written to our database.
- **Logs**: our servers briefly record the route, result and duration of each request. Sign-in events also record your internal identifier. We use these records to keep the service running and to investigate failures and abuse.
- **Delivery network**: the provider that delivers and protects the site processes your IP and connection data (such as browser and country) for that purpose.

### 2.6 Payments

When paid plans are available, payments will be processed by a specialized payment provider.

- **We do not receive or store** full card data.
- **We keep the record of the purchase:** plan, amounts, dates, payment status and transaction identifiers.
- **Tax data** required by law, such as the payer's name and CPF, when issuing a tax document requires it.

## 3. Why we use the data and on what legal basis

| Purpose | Data | Legal basis (LGPD) |
|---|---|---|
| Create and keep your account, authenticate you and save your progress | email, provider data, progress, session | Performance of a contract (art. 7, V) |
| Provide lessons, reviews, labs and the leaderboard | progress, leaderboard name | Performance of a contract (art. 7, V) |
| Send the sign-in link and the welcome email | email, name, language | Performance of a contract (art. 7, V) |
| Send streak reminders, review alerts and the weekly report, which you can turn off | email, name, progress, language | Legitimate interest (art. 7, IX), with an opt-out at any time |
| Protect the service from abuse, fraud and attacks | IP, logs, session | Legitimate interest (art. 7, IX) |
| Process payments and meet tax obligations | purchase and tax data | Performance of a contract (art. 7, V) and legal obligation (art. 7, II) |
| Answer requests, comply with the law and defend rights | data needed in each case | Legal obligation (art. 7, II) and exercise of rights (art. 7, VI) |
| Improve the content and the product | progress, in aggregate | Legitimate interest (art. 7, IX) |

We do not use your data for advertising, do not build profiles for third-party marketing and make no automated decisions with legal effects on you. XP, streaks, reviews and leaderboard positions are calculated automatically from your use.

## 4. Guest mode

You can try lessons without an account. We then create an anonymous guest profile, with no email, tied to a session cookie in your browser, to keep your progress.

- **When you create an account:** the guest's progress moves to it.
- **Limits:** guests do not appear on the leaderboard and cannot use labs.
- **Inactivity:** guest profiles inactive for 12 months may be deleted.

## 5. What other people see

Signed-in users see, on the **weekly leaderboard**, your **leaderboard name** and the XP you earned that week. Your email is never shown to other users.

## 6. Cookies and browser storage

We only use what the site needs to work:

| Name | Purpose | Duration |
|---|---|---|
| \`__Host-cd_session\` (or \`cd_session\`) | Keeps you signed in. Essential. | 30 days |
| \`__Host-cd_oauth\` (or \`cd_oauth\`) | Protects signing in with GitHub or Google from fraud. Essential. | 10 minutes |
| \`NEXT_LOCALE\` | Remembers the language you chose. | 1 year |
| Local storage (\`localStorage\`) | Remembers the track you are studying. | Until you clear your browser data |
| Delivery network security cookies | Protection against bots and abuse, set by the network provider. | Short-lived |

We use no third-party advertising or analytics cookies. If you block the essential cookies, you cannot stay signed in.

## 7. Who we share data with

We do not sell or rent personal data. We share it only with providers that help us run the service (**processors**), as far as needed and under a duty to protect it. These are the categories:

| Category | What it does | Where |
|---|---|---|
| Delivery network and DNS | Delivers the site, resolves the domain and protects it from attacks | United States and global network |
| Email delivery | Sends the platform's emails | United States |
| Hosting | Servers that run CertDaily and its database | Brazil or abroad |
| Payments | Processes charges, once paid plans exist | Depends on the provider |

If you want to know which companies are in use in each category, ask through the privacy channel and we will tell you, as art. 18, VII, of the LGPD guarantees.

**GitHub and Google** take part only if you choose to sign in with them. The exchange of data with them is then also governed by their own privacy policies.

We may also share data when the law requires it, by order of a competent authority, or to protect the rights of CertDaily, its users or others.

## 8. International transfers

Some providers are outside Brazil, mainly in the United States. These transfers follow art. 33 of the LGPD: they are needed to perform our contract with you and are covered by contractual data protection guarantees from those providers.

## 9. How long we keep data

| Data | Period |
|---|---|
| Account and progress | While the account exists. After a deletion request, we delete it within 30 days. |
| Sessions | 30 days, or until you sign out. |
| Email sign-in links | Valid for 15 minutes and one use. The record is deleted within 1 day after it expires. |
| Emails sent | 90 days. |
| Lab environments | Deleted when the lab ends. |
| Logs | Briefly, usually up to 30 days. |
| Guest profiles | May be deleted after 12 months without activity. |
| Payment and tax records | For as long as tax law requires (usually 5 years). |

We may keep data longer when the law requires it or to exercise rights in legal proceedings.

## 10. Security

We take technical and organizational measures to protect your data:

- encrypted connections (HTTPS);
- session and sign-in tokens stored only as hashes;
- protected cookies (\`HttpOnly\`, \`Secure\` and \`SameSite\`);
- blocking of requests sent from other sites;
- each lab isolated in its own environment, with no access to the internet or to other environments;
- restricted access to the servers.

No system is completely secure. If a security incident could bring you relevant risk or harm, we will notify you and Brazil's National Data Protection Authority (ANPD), as art. 48 of the LGPD requires.

## 11. Your rights

Under art. 18 of the LGPD you may, at any time:

1. Confirm whether we process your data.
2. Access your data.
3. Correct incomplete, inaccurate or outdated data. You can change your leaderboard name yourself in your profile.
4. Ask us to anonymize, block or delete data that is unnecessary, excessive or processed in breach of the LGPD.
5. Receive your data in a structured format (portability).
6. Ask us to delete your data and your account.
7. Know who we share your data with.
8. Know that you may refuse consent, and what follows, when consent is the legal basis.
9. Withdraw consent, where applicable.
10. Object to processing based on legitimate interest, such as email reminders.
11. Ask for a review of decisions made solely by automated processing.

To exercise any of these rights, write to **${email}** from your account's email. We may ask you to confirm your identity to protect you. We answer within 15 days.

You may also file a complaint with the ANPD (gov.br/anpd).

## 12. Children and teenagers

CertDaily is meant for people aged **13 and over**.

- **Ages 13 to 17:** use requires the permission and supervision of a parent or legal guardian, who is also responsible for any paid plan.
- **Under 13:** CertDaily must not be used. If we learn that a user is under 13, we will delete the account and its data.

We always process teenagers' data in their best interest, as art. 14 of the LGPD requires:

- we collect only what the service needs;
- we show no ads;
- we do not share that data for commercial purposes.

Parents or guardians may ask to access, correct or delete a teenager's data at any time at **${email}**.

## 13. Emails you get

- **Always sent:** the sign-in link and the welcome email, because they are part of how the account works.
- **Optional:** streak reminders (uptime at risk and uptime ended), on-call alerts and the weekly report.
  - They are on by default.
  - You turn each one off in your profile, with the "Unsubscribe" link in the email footer, or with your mail app's unsubscribe button.
  - We send at most one of them a day.

## 14. Changes to this Policy

We may update this Policy to reflect changes to the service or the law. We will announce relevant changes by email or on the site reasonably in advance. The date of the version in force is at the top of this page.

## 15. Contact

${controller} · ${email}
`;

export const privacy = { "pt-br": ptBR, en };

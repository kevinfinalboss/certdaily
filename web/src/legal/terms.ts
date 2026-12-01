import { legal } from "./meta";

const { controller, supportEmail: email, site } = legal;

const ptBR = `
Estes Termos de Uso regem o uso do CertDaily (${site}). Ao criar uma conta, entrar como visitante ou usar o serviço de qualquer forma, você concorda com eles e com a [Política de Privacidade](/pt-br/privacy). Se não concordar, não use o CertDaily.

## 1. Quem presta o serviço

O CertDaily é mantido por **${controller}**, pessoa física, a quem estes Termos se referem como "CertDaily", "nós" ou "nosso".

Contato: **${email}**.

## 2. O serviço

O CertDaily é uma plataforma de estudo diário para profissionais de tecnologia. Ela oferece:

- lições curtas com exercícios;
- revisões espaçadas (plantão);
- um manual de conceitos;
- labs práticos em ambientes reais e temporários;
- recursos de gamificação, como XP, sequência de dias (uptime) e ranking semanal.

O serviço está em evolução. Podemos adicionar, mudar ou remover recursos e conteúdos. Mudanças que reduzam de forma relevante o que você contratou em um plano pago seguem a seção 6.

## 3. Quem pode usar

- **A partir de 18 anos**, você pode usar o CertDaily por conta própria.
- **De 13 a 17 anos**, só com a autorização e o acompanhamento dos pais ou do responsável legal. Ao permitir o uso, o responsável aceita estes Termos em nome do adolescente e responde pelos atos dele no serviço e por qualquer contratação de plano pago.
- **Abaixo de 13 anos**, o CertDaily não pode ser usado. Se identificarmos uma conta de alguém com menos de 13 anos, ela será encerrada e os dados excluídos.

## 4. Sua conta

- **Como entrar:** com um link enviado por e-mail, ou com sua conta GitHub ou Google. Não há senha no CertDaily, então a segurança do seu acesso depende da segurança do seu e-mail e das suas contas nesses provedores.
- **Seus dados:** informe dados verdadeiros. A conta é pessoal e intransferível; não compartilhe o seu acesso.
- **Modo visitante:** você pode experimentar lições sem conta. O progresso fica ligado ao seu navegador e passa para a conta quando você a cria. Visitantes não usam labs nem aparecem no ranking.
- **Acesso indevido:** avise-nos imediatamente em **${email}** se suspeitar que alguém acessou sua conta.

## 5. Planos gratuito e pagos

O CertDaily tem um plano gratuito e planos pagos. O que cada plano inclui, o preço e a periodicidade da cobrança ficam na [página de planos](/pt-br/pricing), na versão vigente no momento da contratação.

## 6. Pagamentos, renovação e cancelamento

Esta seção vale quando os planos pagos estiverem disponíveis.

- **Cobrança:** os planos pagos são cobrados antecipadamente, por mês ou por ano, pelo meio de pagamento escolhido, por meio de um provedor de pagamentos.
- **Renovação automática:** a assinatura renova automaticamente ao fim de cada período, pelo mesmo valor vigente, até você cancelar. Você será avisado antes de qualquer reajuste.
- **Período de teste:** se um plano tiver período de teste gratuito, você pode cancelar durante o teste sem ser cobrado. Se não cancelar, a cobrança começa ao fim do teste.
- **Cancelamento:** você pode cancelar a qualquer momento, sem multa. Os recursos pagos continuam disponíveis até o fim do período já pago, e não há nova cobrança.
- **Direito de arrependimento:** você pode desistir da contratação em até **7 (sete) dias** contados da contratação ou da primeira cobrança, com reembolso integral do valor pago, conforme o art. 49 do Código de Defesa do Consumidor. Basta pedir em **${email}**.
- **Outros reembolsos:** fora do prazo de arrependimento, o cancelamento interrompe as renovações futuras, sem reembolso proporcional do período em curso. Isso não afeta os direitos que a lei garante em caso de falha do serviço.
- **Mudança de preço:** reajustes valem a partir da renovação seguinte e serão avisados com pelo menos 30 dias de antecedência. Você pode cancelar antes de o novo preço começar a valer.
- **Falha no pagamento:** se a cobrança não for aprovada, os recursos pagos podem ser suspensos até a regularização. Sua conta e seu progresso continuam preservados no plano gratuito.
- **Menores:** a contratação por adolescentes deve ser feita pelo responsável legal.
- **Tributos:** os preços informados incluem os tributos aplicáveis, salvo indicação em contrário.

## 7. Labs práticos e uso aceitável

Os labs dão a você um ambiente real, isolado e temporário, para praticar. Para que funcionem para todos, é **proibido**:

- usar os labs para minerar criptomoedas, hospedar serviços, enviar spam ou qualquer finalidade alheia ao aprendizado;
- atacar, varrer ou tentar acessar sistemas, redes ou serviços de terceiros, inclusive do próprio CertDaily;
- tentar escapar do isolamento do ambiente, acessar ambientes de outros usuários ou contornar limites de recursos e de tempo;
- armazenar, executar ou distribuir conteúdo ilegal, malicioso ou que viole direitos de terceiros;
- automatizar a criação de contas, de labs ou de respostas, ou usar o serviço de forma a prejudicar outros usuários ou a infraestrutura;
- colocar dados pessoais, senhas ou segredos reais dentro de um lab.

Os ambientes de lab são temporários e apagados ao fim do tempo do lab, sem cópia. Alguns labs publicam uma página de visualização acessível por um endereço próprio enquanto estão ativos.

**Vulnerabilidades:** se você encontrar uma falha de segurança, informe em **${email}** e não a explore além do necessário para demonstrá-la. Testes contra o CertDaily fora do seu próprio ambiente de lab precisam de autorização prévia por escrito.

## 8. Conduta e nome no ranking

O nome que você escolhe aparece para outros usuários no ranking. Ele não pode:

- ser ofensivo, discriminatório ou obsceno;
- fingir ser outra pessoa;
- divulgar dados pessoais de terceiros.

Podemos alterar ou remover nomes que violem esta regra.

## 9. Conteúdo e propriedade intelectual

As lições, exercícios, textos do manual, labs, imagens, a marca CertDaily e o software do serviço pertencem ao CertDaily ou aos seus licenciantes. Concedemos a você uma licença pessoal, limitada, não exclusiva e intransferível para usá-los dentro do serviço, para estudo próprio.

Você **não pode**:

- copiar, revender ou redistribuir o conteúdo;
- extrair o conteúdo de forma automatizada;
- usá-lo para treinar sistemas de inteligência artificial;
- usá-lo para criar um serviço concorrente.

Docker, Kubernetes e outras tecnologias citadas são marcas dos seus respectivos titulares. O CertDaily **não é afiliado** a esses titulares nem a organizações certificadoras, e **não emite certificações oficiais**. Nomes de certificações aparecem apenas como referência de estudo.

## 10. XP, sequência e ranking

XP, sequência de dias, recordes e posições no ranking:

- servem para motivar o estudo;
- **não têm valor monetário**;
- não podem ser trocados, vendidos ou transferidos.

Podemos corrigir valores calculados por erro do sistema, e zerar ou remover pontuações obtidas por fraude, automação ou violação destes Termos.

## 11. Disponibilidade

Trabalhamos para manter o CertDaily disponível, mas não garantimos funcionamento ininterrupto ou livre de erros. O serviço pode ficar indisponível para manutenção, atualizações ou por falhas de terceiros, como provedores de hospedagem, rede e e-mail. Quando possível, avisaremos sobre manutenções programadas.

## 12. Suspensão e encerramento

- **Por você:** pode encerrar sua conta quando quiser, pedindo a exclusão em **${email}**. O cancelamento de planos pagos segue a seção 6.
- **Por nós:** podemos suspender ou encerrar contas que violem estes Termos ou a lei, ou que ponham em risco outros usuários ou o serviço. Avisaremos quando possível e permitido.
- **Reembolso:** se encerrarmos uma conta paga sem que você tenha violado estes Termos, reembolsaremos proporcionalmente o período pago e não utilizado.
- **Encerramento do serviço:** se o CertDaily for descontinuado, avisaremos com antecedência razoável e reembolsaremos os períodos pagos e não utilizados.

## 13. Responsabilidade

- O CertDaily é um serviço educacional. Não garantimos aprovação em exames, certificações, entrevistas ou empregos.
- Os comandos e configurações ensinados devem ser aplicados com cuidado. Não nos responsabilizamos pelo uso que você fizer deles em sistemas reais fora dos labs.
- Na máxima extensão permitida pela lei, não respondemos por danos indiretos ou lucros cessantes decorrentes do uso do serviço.

Nada nestes Termos exclui ou limita os direitos que você tem como consumidor, em especial os previstos no Código de Defesa do Consumidor.

## 14. Mudanças nestes Termos

Podemos atualizar estes Termos. Mudanças relevantes serão avisadas por e-mail ou no site com pelo menos 30 dias de antecedência, salvo quando a mudança for exigida por lei. Se você não concordar, pode encerrar sua conta antes de a mudança valer. Continuar usando o serviço depois disso significa aceitar a nova versão.

## 15. Comunicações

Podemos enviar comunicações sobre a sua conta, pagamentos e mudanças nestes Termos para o e-mail cadastrado. Os e-mails opcionais (lembretes e relatórios) podem ser desligados a qualquer momento, como explica a Política de Privacidade.

## 16. Lei aplicável e foro

Estes Termos são regidos pelas leis da República Federativa do Brasil. Fica eleito o foro do domicílio do consumidor para resolver qualquer controvérsia. Antes de recorrer ao Judiciário, você pode procurar uma solução amigável pelo e-mail **${email}** ou pela plataforma consumidor.gov.br.

## 17. Disposições gerais

- **Validade das cláusulas:** se alguma cláusula for considerada inválida, as demais continuam valendo.
- **Tolerância:** deixar de exigir um direito não significa renunciar a ele.
- **Acordo integral:** estes Termos, a Política de Privacidade e as condições do plano contratado formam o acordo integral entre você e o CertDaily.

## 18. Contato

${controller} · ${email}
`;

const en = `
These Terms of Use govern your use of CertDaily (${site}). By creating an account, entering as a guest or using the service in any way, you agree to them and to the [Privacy Policy](/en/privacy). If you do not agree, do not use CertDaily.

## 1. Who provides the service

CertDaily is run by **${controller}**, an individual, referred to in these Terms as "CertDaily", "we", "us" or "our".

Contact: **${email}**.

## 2. The service

CertDaily is a daily study platform for technology professionals. It offers:

- short lessons with exercises;
- spaced reviews (on call);
- a manual of concepts;
- hands-on labs in real, temporary environments;
- gamification features such as XP, a day streak (uptime) and a weekly leaderboard.

The service keeps evolving. We may add, change or remove features and content. Changes that materially reduce what you paid for in a paid plan follow section 6.

## 3. Who can use it

- **From age 18**, you may use CertDaily on your own.
- **Ages 13 to 17**, only with the permission and supervision of a parent or legal guardian. By allowing use, the guardian accepts these Terms on the teenager's behalf and is responsible for their actions on the service and for any paid plan.
- **Under 13**, CertDaily must not be used. If we find an account of someone under 13, we will close it and delete its data.

## 4. Your account

- **How you sign in:** with a link sent by email, or with your GitHub or Google account. CertDaily has no passwords, so the security of your access depends on the security of your email and of your accounts with those providers.
- **Your details:** give accurate information. Your account is personal and non-transferable; do not share your access.
- **Guest mode:** you can try lessons without an account. Progress is tied to your browser and moves to your account when you create one. Guests cannot use labs and do not appear on the leaderboard.
- **Unauthorized access:** tell us right away at **${email}** if you think someone accessed your account.

## 5. Free and paid plans

CertDaily has a free plan and paid plans. What each plan includes, its price and billing period are on the [plans page](/en/pricing), in the version in force when you subscribe.

## 6. Payments, renewal and cancellation

This section applies once paid plans are available.

- **Billing:** paid plans are charged in advance, monthly or yearly, to the payment method you choose, through a payment provider.
- **Automatic renewal:** your subscription renews automatically at the end of each period, at the price in force, until you cancel. We will tell you before any price change.
- **Trial:** if a plan has a free trial, you can cancel during the trial without being charged. If you do not cancel, billing starts when the trial ends.
- **Cancellation:** you can cancel anytime, with no fee. Paid features stay available until the end of the period already paid, and you are not charged again.
- **Right of withdrawal:** you may withdraw within **7 (seven) days** of subscribing or of the first charge and get a full refund, as art. 49 of Brazil's Consumer Protection Code provides. Just ask at **${email}**.
- **Other refunds:** after the withdrawal period, cancelling stops future renewals, with no pro rata refund of the current period. This does not affect your legal rights if the service fails.
- **Price changes:** new prices apply from the next renewal and are announced at least 30 days in advance. You can cancel before the new price takes effect.
- **Failed payments:** if a charge is declined, paid features may be suspended until it is settled. Your account and progress are kept on the free plan.
- **Minors:** subscriptions for teenagers must be made by their legal guardian.
- **Taxes:** prices include applicable taxes unless stated otherwise.

## 7. Hands-on labs and acceptable use

Labs give you a real, isolated and temporary environment to practice in. So that they work for everyone, you **must not**:

- use labs to mine cryptocurrency, host services, send spam or for any purpose other than learning;
- attack, scan or try to access third-party systems, networks or services, including CertDaily's own;
- try to escape the environment's isolation, access other users' environments or get around resource and time limits;
- store, run or distribute illegal or malicious content, or content that infringes others' rights;
- automate the creation of accounts, labs or answers, or use the service in ways that harm other users or the infrastructure;
- put personal data, passwords or real secrets in a lab.

Lab environments are temporary and deleted when the lab ends, with no copy kept. Some labs publish a preview page at its own address while they run.

**Vulnerabilities:** if you find a security flaw, report it to **${email}** and do not exploit it beyond what is needed to show it. Testing CertDaily outside your own lab environment requires prior written permission.

## 8. Conduct and your leaderboard name

The name you choose is shown to other users on the leaderboard. It must not:

- be offensive, discriminatory or obscene;
- impersonate anyone;
- disclose other people's personal data.

We may change or remove names that break this rule.

## 9. Content and intellectual property

Lessons, exercises, manual texts, labs, images, the CertDaily brand and the service's software belong to CertDaily or its licensors. We grant you a personal, limited, non-exclusive and non-transferable license to use them within the service for your own study.

You **must not**:

- copy, resell or redistribute the content;
- extract the content by automated means;
- use it to train artificial intelligence systems;
- use it to build a competing service.

Docker, Kubernetes and other technologies mentioned are trademarks of their owners. CertDaily is **not affiliated** with them or with any certification body, and **does not issue official certifications**. Certification names appear only as a study reference.

## 10. XP, streaks and the leaderboard

XP, day streaks, records and leaderboard positions:

- exist to motivate study;
- **have no monetary value**;
- cannot be exchanged, sold or transferred.

We may correct values computed by a system error, and reset or remove scores obtained by fraud, automation or breach of these Terms.

## 11. Availability

We work to keep CertDaily available but do not guarantee uninterrupted or error-free operation. The service may be unavailable for maintenance, updates or failures of third parties such as hosting, network and email providers. When possible, we will announce scheduled maintenance.

## 12. Suspension and termination

- **By you:** you can close your account anytime by asking for deletion at **${email}**. Cancelling paid plans follows section 6.
- **By us:** we may suspend or close accounts that break these Terms or the law, or put other users or the service at risk. We will give notice when possible and allowed.
- **Refunds:** if we close a paid account without any breach of these Terms by you, we will refund the paid, unused period pro rata.
- **End of the service:** if CertDaily is discontinued, we will give reasonable notice and refund paid, unused periods.

## 13. Liability

- CertDaily is an educational service. We do not guarantee that you will pass exams, get certifications, interviews or jobs.
- Apply the commands and configurations you learn with care. We are not responsible for how you use them on real systems outside the labs.
- To the fullest extent the law allows, we are not liable for indirect damages or lost profits arising from use of the service.

Nothing in these Terms excludes or limits your rights as a consumer, in particular those under Brazil's Consumer Protection Code.

## 14. Changes to these Terms

We may update these Terms. We will announce relevant changes by email or on the site at least 30 days in advance, unless the law requires the change sooner. If you do not agree, you can close your account before the change takes effect. Using the service after that means you accept the new version.

## 15. Communications

We may send messages about your account, payments and changes to these Terms to your registered email. Optional emails (reminders and reports) can be turned off anytime, as the Privacy Policy explains.

## 16. Governing law and venue

These Terms are governed by the laws of the Federative Republic of Brazil. Any dispute will be resolved in the courts of the consumer's domicile. Before going to court, you may seek an amicable solution at **${email}** or on the consumidor.gov.br platform.

## 17. General

- **Severability:** if any clause is held invalid, the others remain in force.
- **No waiver:** not enforcing a right does not waive it.
- **Entire agreement:** these Terms, the Privacy Policy and the conditions of the plan you subscribe to form the entire agreement between you and CertDaily.

## 18. Contact

${controller} · ${email}
`;

export const terms = { "pt-br": ptBR, en };

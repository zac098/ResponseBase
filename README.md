# ResponseBase

Mapa de pessoas e abrangências para o piloto departamental da RENAPSI. Requer Windows 10 ou 11 de 64 bits e um navegador moderno. O piloto inclui seis pessoas fictícias no RH e um setor DP vazio.

## Testar o portátil

1. Extraia todo o ZIP em uma pasta com permissão de escrita. Execute ResponseBase.exe e mantenha a janela do programa aberta enquanto usa o mapa no navegador.
2. No primeiro acesso, o navegador abre a ativação do administrador geral com um código preenchido. Informe seu e-mail @renapsi.com, defina uma senha de pelo menos dez caracteres e aceite os termos. Se a janela do navegador não abrir, copie o endereço apresentado pelo programa. Esse primeiro endereço é privado.
3. Em **Convidar pessoa**, escolha um e-mail institucional, perfil e departamento. Entregue o código diretamente ao titular pelo e-mail institucional. Na tela inicial o convidado usa **Ativar conta com convite**, informa o código e cria a própria senha. No teste local, use outra janela privada no mesmo computador para comparar perfis.
4. Pesquise **admissao**, **rescisão** ou um nome. Clique no resultado para localizar a mesa e consultar as responsabilidades. A consulta pública entre setores exige uma sessão autenticada.
5. Em **Editar mapa**, arraste mesas e retângulos. Clique em uma área para alterar suas dimensões. Crie cargos, pessoas e abrangências no setor selecionado. O zoom e o enquadramento ficam no canto inferior da planta.
6. No perfil, registre início e fim das férias. Em **Abrangências**, abra cada serviço, marque os responsáveis e indique os substitutos do titular no período. Um mesmo serviço pode ter vários responsáveis. A busca de serviço considera os disponíveis no dia de Brasília. A busca por nome inclui quem está de férias.
7. Para encerrar o servidor local, feche a janela do programa. Para levar o piloto a outro PC, copie toda a pasta depois de fechar o programa. Os cadastros, convites e hashes de senha ficam em dados/base.json. Trate a pasta como informação interna. Copie-a com o servidor desligado para backup e restaure-a antes de reiniciar.

## Instalar e compartilhar

Execute ResponseBase-Instalador-x64.exe e aceite os termos. A instalação padrão é por usuário. Deixe o endereço em branco para teste local. Para o departamento, informe a origem HTTPS do servidor (exemplo de formato: https://mapa.seu-dominio.com). O atalho do Menu Iniciar abre o ResponseBase no navegador padrão. A configuração fica em servidor.txt na pasta da instalação. A desinstalação preserva dados locais.

O modo compartilhado exige uma única instância central e uma origem HTTPS acessível aos funcionários, inclusive de casa. O GitHub guarda o código do projeto. O banco e os convites ficam no servidor do departamento. O piloto usa entrega manual do convite pelo administrador.

### Servidor central

Na máquina do servidor, use o executável sem servidor.txt configurado, defina RB_ORIGIN como a origem HTTPS pública, RB_DATA como uma pasta privada com backup e RB_NO_BROWSER=1. Inicie o processo sob uma conta de serviço. O mesmo código compila para Linux com Go 1.24 ou superior. Rode apenas um processo por pasta de dados.

O processo escuta em 127.0.0.1:18765. RB_PORT permite trocar essa porta. Configure um proxy reverso HTTPS na mesma máquina, preservando o cabeçalho Host público. Por exemplo, no Caddy, substitua o domínio abaixo por um que a TI controle e que aponte para o servidor.

    mapa.seu-dominio.com {
        reverse_proxy 127.0.0.1:18765
    }

No primeiro início, abra privadamente o endereço de ativação mostrado no console. Esse código expira ao reiniciar o processo ou ativar a primeira conta. Os convites seguintes valem por 24 horas. A TI precisa fornecer DNS, TLS e acesso de rede antes do teste remoto. Os clientes consultam as alterações compartilhadas a cada 15 segundos enquanto o mapa está em consulta. Edições concorrentes do mesmo setor são verificadas por versão.

## Gerar os pacotes

No Linux, com Go 1.24+, Python 3 e NSIS 3 com suporte a Unicode, execute `bash packaging/build.sh` na raiz. Os arquivos ficam em dist/. O portátil inclui o executável, este guia e os termos. O instalador e o aplicativo são distribuídos sem assinatura digital. As instruções para manutenção da licença estão em terms/TERMS_MAINTENANCE_GUIDE.txt.

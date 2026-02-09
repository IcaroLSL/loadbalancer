
# Instruções rápidas para executar o Load Balancer neste repositório.

## Pré-requisitos
-------------
- Python 3.8+ instalado
- Virtual environment recomendado (ex.: `.venv`)

## Instalação (recomendada)
------------------------
1. Crie e ative a virtualenv na raiz do projeto:

	 - Linux / macOS

		 ```bash
        python3 -m venv .venv
		 source .venv/bin/activate
		 ```

	 - Windows (PowerShell)

		 ```powershell
		 python -m venv .venv
		 .\.venv\Scripts\Activate.ps1
		 ```

2. Instale dependências:

	 ```bash
	 pip install -r requirements.txt
	 ```

## Executando o programa
---------------------
O código principal está em `src/main.py`.

Exemplos:

- Linux / macOS

	```bash
	python3 src/main.py 192.168.0.111 192.168.0.112 192.168.0.113
	```

- Windows

	```powershell
	python src/main.py 192.168.0.111 192.168.0.112 192.168.0.113
	```

## Observações
-----------
- Não coloque seu código dentro da pasta da virtualenv (`.venv`). Mantenha `src/` e arquivos do projeto fora de `.venv`.
- Para rodar como outra porta (opcional):
    Exemplo para usar a porta 3000:

        - Linux / macOS 

        ```bash
        python src/main.py 192.168.0.111 192.168.0.112 192.168.0.113 --port 3000
        ```

        - Windows

        ```powershell
        python src/main.py 192.168.0.111 192.168.0.112 192.168.0.113 --port 3000
        ```
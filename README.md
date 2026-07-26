## Awe API

O Awe API é uma API Rest para o [Awe](https://github.com/andradeatdev/awe).

### Endpoints

#### Auth

| Método | Endpoint                           | Descrição                      |
| ------ | ---------------------------------- | ------------------------------ |
| POST   | `/api/v1/auth/signup`              | Criar uma conta                |
| POST   | `/api/v1/auth/signin`              | Entrar na conta                |
| POST   | `/api/v1/auth/signout`             | Encerrar a sessão              |
| POST   | `/api/v1/auth/refresh`             | Renovar o token de acesso      |
| POST   | `/api/v1/auth/forgot-password`     | Solicitar redefinição de senha |
| POST   | `/api/v1/auth/reset-password`      | Redefinir a senha com token    |
| POST   | `/api/v1/auth/verify-email`        | Confirmar o e-mail             |
| POST   | `/api/v1/auth/resend-verification` | Reenviar e-mail de verificação |

#### Me

| Método | Endpoint              | Descrição                             |
| ------ | --------------------- | ------------------------------------- |
| GET    | `/api/v1/me`          | Obter o perfil do usuário autenticado |
| PATCH  | `/api/v1/me`          | Atualizar perfil                      |
| PATCH  | `/api/v1/me/password` | Alterar senha                         |
| DELETE | `/api/v1/me`          | Excluir a própria conta               |

#### Feeds

| Método | Endpoint                       | Descrição           |
| ------ | ------------------------------ | ------------------- |
| GET    | `/api/v1/feeds`                | Listar feed         |

#### Users

| Método | Endpoint                              | Descrição                   |
| ------ | ------------------------------------- | --------------------------- |
| GET    | `/api/v1/users/{id}`                  | Obter usuário pelo ID       |
| GET    | `/api/v1/users/{id}/posts`            | Listar posts do usuário     |
| GET    | `/api/v1/users/{id}/followers`        | Listar seguidores           |
| GET    | `/api/v1/users/{id}/following`        | Listar usuários seguidos    |
| POST   | `/api/v1/users/{id}/follows/{target}` | Seguir um usuário           |
| DELETE | `/api/v1/users/{id}/follows/{target}` | Deixar de seguir um usuário |
| POST   | `/api/v1/users/{id}/blocks/{target}`  | Bloquear um usuário         |
| DELETE | `/api/v1/users/{id}/blocks/{target}`  | Desbloquear um usuário      |
| GET    | `/api/v1/users?search=joao`           | Buscar usuários             |

#### Posts

| Método | Endpoint                       | Descrição               |
| ------ | ------------------------------ | ----------------------- |
| GET    | `/api/v1/posts`                | Listar todos os posts   |
| GET    | `/api/v1/posts/{postId}`       | Obter um post           |
| POST   | `/api/v1/posts`                | Criar um post           |
| PATCH  | `/api/v1/posts/{postId}`       | Atualizar um post       |
| PATCH  | `/api/v1/comments/{commentId}` | Atualizar um comentário |
| DELETE | `/api/v1/posts/{postId}`       | Excluir um post         |

#### Comments

| Método | Endpoint                          | Descrição          |
| ------ | --------------------------------- | ------------------ |
| GET    | `/api/v1/posts/{postId}/comments` | Listar comentários |
| POST   | `/api/v1/posts/{postId}/comments` | Criar comentário   |
| DELETE | `/api/v1/comments/{commentId}`    | Excluir comentário |

#### Likes

| Método | Endpoint                       | Descrição       |
| ------ | ------------------------------ | --------------- |
| GET    | `/api/v1/posts/{postId}/likes` | Listar curtidas |
| POST   | `/api/v1/posts/{postId}/likes` | Curtir um post  |
| DELETE | `/api/v1/posts/{postId}/likes` | Remover curtida |

### Authentication

Todas as requisições precisam ser autenticadas com um token JWT.

### Convencões de Resposta

Todas as respostas usam JSON com estrutura padronizada via `pkg/httpx`.

#### Sucesso (2xx)

```json
{
  "data": {
    "id": 1,
    "nickname": "joao",
    "email": "joao@email.com"
  }
}
```

#### Erro (4xx/5xx)

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid request",
    "details": {
      "email": "must be a valid email",
      "password": "is required"
    }
  }
}
```

#### Códigos de Erro

| Code | Status | Descrição |
|------|--------|-----------|
| `VALIDATION_ERROR` | 422 | Dados inválidos (com `details` por campo) |
| `INVALID_JSON` | 400 | Body não é JSON válido |
| `USER_NOT_FOUND` | 404 | Usuário não encontrado |
| `EMAIL_ALREADY_EXISTS` | 409 | Email já está em uso |
| `NICKNAME_ALREADY_EXISTS` | 409 | Nickname já está em uso |
| `INVALID_CREDENTIALS` | 401 | Email ou senha inválidos |
| `INTERNAL_ERROR` | 500 | Erro interno do servidor |

#### Como Usar no Handler

```go
user, err := h.service.Create(r.Context(), req)
if err != nil {
    var appErr httpx.AppError
    if errors.As(err, &appErr) {
        httpx.Error(w, appErr.Status, appErr.Code, appErr.Message)
        return
    }
    httpx.Error(w, 500, "INTERNAL_ERROR", "Internal server error")
    return
}

httpx.JSON(w, http.StatusCreated, user)
```

#### Definindo Erros no Domínio

```go
var ErrUserNotFound = httpx.AppError{
    Code:    "USER_NOT_FOUND",
    Message: "User not found",
    Status:  http.StatusNotFound,
}
```


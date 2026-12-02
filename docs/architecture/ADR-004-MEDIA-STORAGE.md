# ADR-004 — Armazenamento Audiovisual Compatível com S3

- **Status:** Aprovado
- **Data:** 2026-12-01
- **Responsáveis:** `sinaliza-software-architect`, `sinaliza-backend-data-engineer`, `sinaliza-security-privacy-engineer`

---

## 1. Contexto

A Libras é uma língua de modalidade espaço-visual. O ensino eficaz exige vídeos reais de pessoas surdas fluentes sinalizando, com reprodução rápida, suporte a loop contínuo, controle de velocidade (`0.5x`, `0.75x`, `1.0x`), múltiplos ângulos quando necessário e enquadramento corporal completo (mãos, torso e face). Hoje o repositório não possui armazenamento nem reprodução real de mídia.

## 2. Decisão

Adotar uma camada de armazenamento de objetos **compatível com a API S3**, abstraída no backend Go por uma interface `media.Storage`:

1. **Ambientes:**
   - **Desenvolvimento local:** **MinIO** em container Docker (`docker-compose.yml`), garantindo paridade real de protocolo S3 sem custo externo.
   - **Staging / Produção:** **Cloudflare R2** (recomendado pela ausência de taxa de egresso de vídeo e integração nativa com CDN HTTPS) ou **AWS S3 + CloudFront**.

2. **Organização de Buckets e Chaves:**
   - Bucket de mídia educacional (`sinaliza-media`):
     - `courses/{course_slug}/signs/{vocabulary_item_id}/{angle}_{asset_id}.{ext}`
     - `courses/{course_slug}/images/{asset_id}.{ext}`
   - Nenhuma mídia bruta é armazenada no PostgreSQL ou no repositório Git.

3. **Fluxo Seguro de Upload (Apenas `instructor` e `admin`):**
   - O cliente autenticado como `instructor` ou `admin` solicita uma **URL pré-assinada de upload** ao backend Go (`POST /api/v1/admin/media/upload-url`) informando `mime_type`, `size_bytes`, `media_type`, `angle`, `signaler_credit`, `license_type` e `consent_reference`.
   - O backend Go valida:
     - Papel (`instructor` ou `admin`).
     - MIME permitido estrito: `video/webm`, `video/mp4`, `image/webp`, `image/png`, `image/jpeg`.
     - Limite de tamanho: máximo `10 MB` para vídeos curtos de sinais e `2 MB` para imagens.
     - Obrigatoriedade de `license_type` e `signaler_credit` (e `consent_reference` para vídeos de pessoas sinalizando).
   - O arquivo é enviado diretamente ao Object Storage via URL pré-assinada com expiração curta (5 minutos) e confirmado em `POST /api/v1/admin/media/{assetId}/confirm`.
   - O backend Go não precisa trafegar streams grandes de upload em memória, mantendo baixo consumo de RAM.

4. **Entrega de Vídeos para Estudantes:**
   - Vídeos de sinais validados são entregues via HTTPS/CDN com `Cache-Control: public, max-age=31536000, immutable` (já que cada revisão de vídeo gera nova `storage_key`) e suporte a `Range Requests` (`206 Partial Content`) para busca e loop fluido.
   - Padrão técnico recomendado de codificação: **WebM (VP9)** como primário e **MP4 (H.264)** para compatibilidade universal (Safari/iOS), duração típica de 2 a 6 segundos, alvo < 2 MB por clipe, sem dependência de áudio.

5. **Privacidade e Direitos de Uso:**
   - Proibido publicar vídeos sem registro de licença e cessão de imagem do sinalizador.
   - Vídeos vinculados a `vocabulary_items` em `draft` ou `in_review` não são expostos nos endpoints públicos/de estudantes.

## 3. Alternativas Avaliadas

| Alternativa | Avaliação | Motivo da Decisão |
|---|---|---|
| **Object Storage S3-compatível: MinIO local + R2/S3 prod (Escolhida)** | Portável, escalável, barato para vídeo (R2 sem egress fee), compatível com SDK padrão | Melhor custo-benefício, independência de fornecedor e alta performance via CDN. |
| Supabase Storage | Simples, mas cria acoplamento adicional ao fornecedor e limites de egresso no plano gratuito | Rejeitada para manter armazenamento independente e padronizado via S3. |
| Disco local do servidor Go | Não escala horizontalmente, perde arquivos em redeploy de containers | Inadequado para produção. |
| Armazenar binários no PostgreSQL (`BYTEA`) | Degrada performance do banco, infla backups e impede CDN | Anti-padrão para vídeo. |

## 4. Consequências

- **Positivas:** carregamento rápido de vídeos em redes móveis, independência de nuvem, rastreabilidade jurídica de cada mídia e baixo uso de memória no serviço Go.
- **Trade-offs:** exige configurar CORS no bucket S3/R2 para permitir `PUT` via URL pré-assinada a partir do domínio do frontend administrativo e configurar cache CDN adequado.

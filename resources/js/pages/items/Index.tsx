import {
    BulkDeleteButton,
    DeleteButton,
    EditLink,
    ExportLink,
    Pager,
    ResourceCard,
    RestoreButton,
    SearchForm,
    Toolbar,
    TrashedSelect,
    useListVisit,
    useSelection,
} from '@/components/resource-list';
import { ResourceTable } from '@/components/resource-table';
import { Badge } from '@/components/ui/badge';
import { useCan } from '@/hooks/use-can';
import AppLayout from '@/layouts/AppLayout';
import type { Item, ListQuery, Paginated } from '@/types';

interface Props {
    items: Paginated<Item>;
    query: ListQuery;
}

export default function Index({ items, query }: Props) {
    const can = useCan();
    const selection = useSelection();
    const list = useListVisit('/items', query, items.per_page, selection.clear);

    return (
        <ResourceCard
            title="Items"
            description="Manage items."
            create={can('item.create') && { href: '/items/create', label: 'New item' }}
            actions={<ExportLink url="/items/export" query={query} />}
        >
            <Toolbar>
                <SearchForm
                    value={query.filter?.search ?? ''}
                    placeholder="Search items"
                    onSearch={(search) => list({ filter: { search } })}
                />
                <TrashedSelect
                    noun="items"
                    value={query.filter?.trashed ?? ''}
                    onChange={(trashed) => list({ filter: { trashed } })}
                />
                {can('item.delete') && (
                    <BulkDeleteButton
                        url="/items/bulk-delete"
                        noun="items"
                        selected={selection.selected}
                        onDeleted={selection.clear}
                    />
                )}
            </Toolbar>

            <ResourceTable
                rows={items.items}
                sort={query.sort}
                onSort={(sort) => list({ sort })}
                empty="No items found."
                selection={
                    can('item.delete')
                        ? {
                              ...selection,
                              label: (item) => `Select ${item.name}`,
                              canSelect: (item) => item.deleted_at === null,
                          }
                        : undefined
                }
                columns={[
                    {
                        id: 'name',
                        header: 'Name',
                        sort: 'name',
                        className: 'font-medium',
                        cell: (item) => (
                            <>
                                {item.name}
                                {item.deleted_at !== null && (
                                    <Badge variant="secondary" className="ml-2">
                                        Deleted
                                    </Badge>
                                )}
                            </>
                        ),
                    },
                    {
                        id: 'sku',
                        header: 'Sku',
                        sort: 'sku',
                        cell: (item) => item.sku,
                    },
                    {
                        id: 'price',
                        header: 'Price',
                        sort: 'price',
                        cell: (item) => item.price,
                    },
                    {
                        id: 'stock',
                        header: 'Stock',
                        sort: 'stock',
                        cell: (item) => item.stock,
                    },
                    {
                        id: 'active',
                        header: 'Active',
                        sort: 'active',
                        cell: (item) => (item.active ? 'Yes' : 'No'),
                    },
                ]}
                actions={(item) =>
                    item.deleted_at === null ? (
                        <>
                            {can('item.update') && <EditLink href={`/items/${item.id}/edit`} />}
                            {can('item.delete') && (
                                <DeleteButton url={`/items/${item.id}`} confirm={`Delete ${item.name}?`} />
                            )}
                        </>
                    ) : (
                        can('item.delete') && <RestoreButton url={`/items/${item.id}/restore`} />
                    )
                }
            />

            <Pager page={items} onPage={(page) => list({ page })} />
        </ResourceCard>
    );
}

Index.layout = [AppLayout, { title: 'Items' }];
